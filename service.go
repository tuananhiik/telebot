package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"telebot/services"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

type SeriesService struct {
	repo     *SeriesRepository
	registry *services.ProviderRegistry
}

func newSeriesService(repo *SeriesRepository, registry *services.ProviderRegistry) *SeriesService {
	return &SeriesService{
		repo:     repo,
		registry: registry,
	}
}

func (s *SeriesService) RegisterSeries(ctx context.Context, chatID int64, link string, totalOverride int) (string, error) {
	provider := s.registry.FindProvider(link)
	if provider == nil {
		return "", fmt.Errorf("không hỗ trợ link này")
	}

	providerName := deriveProviderFromLink(link)

	info, err := provider.FetchEpisodeInfo(ctx, link)
	if err != nil {
		return "", err
	}

	if totalOverride > 0 {
		info.TotalEpisodes = totalOverride
	}

	existing, err := s.repo.GetByChatAndLink(chatID, link)
	if err != nil {
		return "", err
	}

	if existing != nil {
		existing.Provider = providerName
		existing.Title = info.Title
		existing.CurrentEpisode = info.CurrentEpisode
		existing.TotalEpisodes = info.TotalEpisodes
		if err := s.repo.Update(existing); err != nil {
			return "", err
		}
		title := escapeHTML(info.Title)
		escapedLink := escapeHTML(link)
		return fmt.Sprintf("🔁 <b>Đang theo dõi sẵn (ID: %d)</b> <i>%s</i>\n\n📊 Tiến độ: <b>%d/%d tập</b>\n🔗 Link: %s",
			existing.ID, title, info.CurrentEpisode, info.TotalEpisodes, escapedLink), nil
	}

	sr := &Series{
		ChatID:              chatID,
		Link:                link,
		Provider:            providerName,
		Title:               info.Title,
		CurrentEpisode:      info.CurrentEpisode,
		TotalEpisodes:       info.TotalEpisodes,
		LastNotifiedEpisode: info.CurrentEpisode,
	}

	if err := s.repo.Insert(sr); err != nil {
		return "", err
	}

	title := escapeHTML(info.Title)
	escapedLink := escapeHTML(link)
	return fmt.Sprintf("✅ <b>Đã bắt đầu theo dõi (ID: %d)</b> <i>%s</i>\n\n📊 Tiến độ: <b>%d/%d tập</b>\n🔗 Link: %s",
		sr.ID, title, info.CurrentEpisode, info.TotalEpisodes, escapedLink), nil
}

func (s *SeriesService) ListSeries(ctx context.Context, chatID int64) ([]Series, error) {
	return s.repo.ListByChat(chatID)
}

func episodeRangeText(prev, current int) string {
	from := prev + 1
	to := current
	if from == to {
		return fmt.Sprintf("Tập %d", to)
	}
	return fmt.Sprintf("Tập %d → %d", from, to)
}

func formatSeriesItem(s Series) string {
	title := escapeHTML(s.Title)
	link := escapeHTML(s.Link)
	last := s.LastNotifiedEpisode
	current := s.CurrentEpisode
	total := s.TotalEpisodes
	delta := current - last

	status := ""
	if delta > 0 {
		status = fmt.Sprintf("Có tập mới: %s", episodeRangeText(last, current))
	} else {
		status = "Không có tập mới"
	}

	lastUpdated := s.UpdatedAt.Local().Format("02-01-2006 15:04")

	statusIcon := "💤"
	if delta > 0 {
		statusIcon = "🚀"
	}

	return fmt.Sprintf(
		"📺  <b>[%s] %s</b>\n"+
			"🆔 <b>ID:</b> <code>%d</code>\n\n"+
			"📊 <b>Tiến độ:</b> <b>%d/%d tập</b>\n"+
			"%s <b>Trạng thái:</b> %s\n"+
			"🕒 <b>Cập nhật lần cuối:</b> <code>%s</code>\n"+
			"🔗 <b>Link:</b> <a href=\"%s\">Link</a>",
		strings.ToUpper(escapeHTML(s.Provider)),
		title,
		s.ID,
		current, total,
		statusIcon, status,
		lastUpdated,
		link,
	)
}

func formatCheckSeriesMessage(title, link string, current, total int, hasNew bool, rangeText string) string {
	escapedTitle := escapeHTML(title)
	escapedLink := escapeHTML(link)
	if hasNew {
		return fmt.Sprintf("🔔 <b>Có tập mới:</b> <i>%s</i>\n\n🔥 %s\n📊 Tiến độ: <b>%d/%d tập</b>\n🔗 Link: %s",
			escapedTitle, rangeText, current, total, escapedLink)
	}
	return fmt.Sprintf("💤 <b>Chưa có tập mới:</b> <i>%s</i>\n\n📊 Tiến độ: <b>%d/%d tập</b>\n🔗 Link: %s",
		escapedTitle, current, total, escapedLink)
}

func formatScheduledUpdateMessage(id int64, title, link string, current, total int, rangeText string) string {
	escapedTitle := escapeHTML(title)
	escapedLink := escapeHTML(link)
	return fmt.Sprintf("🕒 <b>Cập nhật theo lịch</b>\n\n🆕 <b>Có tập mới:</b> <i>%s</i>\n🆔 <b>ID:</b> <code>%d</code>\n🔥 %s\n📊  Tiến độ: <b>%d/%d tập</b>\n🔗 Link: %s",
		escapedTitle, id, rangeText, current, total, escapedLink)
}

func (s *SeriesService) CheckSeries(ctx context.Context, chatID int64, link string) (string, error) {
	sr, err := s.repo.GetByChatAndLink(chatID, link)
	if err != nil {
		return "", err
	}
	if sr == nil {
		return "", fmt.Errorf("chưa theo dõi link này")
	}

	provider := s.registry.FindProvider(link)
	if provider == nil {
		return "", fmt.Errorf("không hỗ trợ link này")
	}

	info, err := provider.FetchEpisodeInfo(ctx, link)
	if err != nil {
		return "", err
	}

	prev := sr.CurrentEpisode
	sr.Provider = deriveProviderFromLink(link)
	sr.Title = info.Title
	sr.CurrentEpisode = info.CurrentEpisode

	hasNew := info.CurrentEpisode > sr.LastNotifiedEpisode
	rangeText := ""
	if hasNew {
		rangeText = episodeRangeText(prev, info.CurrentEpisode)
		sr.LastNotifiedEpisode = info.CurrentEpisode
	}

	if err := s.repo.Update(sr); err != nil {
		return "", err
	}

	return formatCheckSeriesMessage(info.Title, link, info.CurrentEpisode, info.TotalEpisodes, hasNew, rangeText), nil
}

func (s *SeriesService) CheckSeriesByID(ctx context.Context, chatID int64, id int64) (string, error) {
	sr, err := s.repo.GetByID(id)
	if err != nil {
		return "", err
	}
	if sr == nil {
		return "", fmt.Errorf("không tìm thấy series")
	}
	if sr.ChatID != chatID {
		return "", fmt.Errorf("bạn không có quyền kiểm tra series này")
	}
	return s.CheckSeries(ctx, chatID, sr.Link)
}

func (s *SeriesService) DeleteSeries(ctx context.Context, chatID int64, link string) (string, error) {
	sr, err := s.repo.GetByChatAndLink(chatID, link)
	if err != nil {
		return "", err
	}
	if sr == nil {
		return "", fmt.Errorf("chưa theo dõi link này")
	}
	if err := s.repo.Delete(sr.ID); err != nil {
		return "", err
	}
	title := escapeHTML(sr.Title)
	return fmt.Sprintf("🗑️ <b>Đã xoá theo dõi</b> <i>%s</i>", title), nil
}

func (s *SeriesService) DeleteSeriesByID(ctx context.Context, chatID int64, id int64) (string, error) {
	sr, err := s.repo.GetByID(id)
	if err != nil {
		return "", err
	}
	if sr == nil {
		return "", fmt.Errorf("không tìm thấy series")
	}
	if sr.ChatID != chatID {
		return "", fmt.Errorf("bạn không có quyền xoá series này")
	}
	if err := s.repo.Delete(sr.ID); err != nil {
		return "", err
	}
	title := escapeHTML(sr.Title)
	return fmt.Sprintf("🗑️ <b>Đã xoá theo dõi</b> <i>%s</i>", title), nil
}

func (s *SeriesService) CheckAllSeries(ctx context.Context, b *bot.Bot) error {
	all, err := s.repo.ListAll()
	if err != nil {
		return err
	}

	// Prevent cron from spamming the same reminder many times in one run.
	// Keyed by provider + chat, so every user gets at most one reminder per provider per run.
	remindedProviderChat := map[string]bool{}

	for _, sr := range all {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		provider := s.registry.FindProvider(sr.Link)
		if provider == nil {
			continue
		}

		info, err := provider.FetchEpisodeInfo(ctx, sr.Link)
		if err != nil {
			key := fmt.Sprintf("%s:%d", provider.Name(), sr.ChatID)
			if !remindedProviderChat[key] && (errors.Is(err, services.ErrCookiesMissing) || errors.Is(err, services.ErrCookiesExpired)) {
				remindedProviderChat[key] = true
				reminder := fmt.Sprintf("⚠️ <b>%s</b> hết hạn/thiếu xác thực.\nVui lòng cập nhật thông tin đăng nhập/cookies.", escapeHTML(provider.Name()))
				if provider.Name() == "netflix" {
					reminder = "⚠️ <b>Netflix</b> cookies bị thiếu/đã hết hạn.\nVui lòng cập nhật bằng <code>/cookies</code> (gửi file JSON)."
				}
				_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
					ChatID:    sr.ChatID,
					ParseMode: models.ParseModeHTML,
					Text:      reminder,
				})
			}
			continue
		}

		if info.CurrentEpisode > sr.LastNotifiedEpisode {
			prev := sr.CurrentEpisode
			sr.Provider = deriveProviderFromLink(sr.Link)
			sr.Title = info.Title
			sr.CurrentEpisode = info.CurrentEpisode
			sr.LastNotifiedEpisode = info.CurrentEpisode

			if err := s.repo.Update(&sr); err != nil {
				continue
			}

			rangeText := episodeRangeText(prev, info.CurrentEpisode)
			text := formatScheduledUpdateMessage(sr.ID, info.Title, sr.Link, info.CurrentEpisode, sr.TotalEpisodes, rangeText)

			_, err := b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID:    sr.ChatID,
				Text:      text,
				ParseMode: models.ParseModeHTML,
			})
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func deriveProviderFromLink(link string) string {
	u, err := url.Parse(link)
	if err != nil || u.Hostname() == "" {
		return "unknown"
	}
	host := u.Hostname()
	parts := strings.Split(host, ".")
	if len(parts) == 1 {
		return parts[0]
	}
	return parts[len(parts)-2]
}
