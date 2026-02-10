package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"

	"telebot/services"

	"github.com/joho/godotenv"
	"k8s.io/utils/ptr"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	_ "github.com/mattn/go-sqlite3"
)

var NewProviderRegistry = services.NewProviderRegistry

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN environment variable is required")
	}

	dbPath := os.Getenv("TELEBOT_DB_PATH")
	if dbPath == "" {
		dbPath = "telebot.db"
	}

	db, err := initDB(dbPath)
	if err != nil {
		log.Fatalf("failed to init database: %v", err)
	}
	defer func() {
		_ = db.Close()
	}()

	repo := newSeriesRepository(db)

	cookies, err := parseCookiesFromFile(os.Getenv("COOKIES_FILE"))
	if err != nil {
		log.Fatalf("failed to load netflix cookies: %v", err)
	}
	if len(cookies) == 0 {
		log.Println("Cảnh báo: Chưa tải được cookies Netflix. Tính năng Netflix sẽ không hoạt động cho đến khi bạn cập nhật cookies.")
	}

	registry := NewProviderRegistry(
		&services.VieONProvider{},
		&services.FPTPlayProvider{},
		&services.IQIYIProvider{},
		&services.YoukuProvider{},
		&services.TV360Provider{},
		&services.NetflixProvider{
			Cookies: cookies,
		},
	)
	service := newSeriesService(repo, registry)

	b, err := bot.New(token, bot.WithDefaultHandler(func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.CallbackQuery != nil {
			handleCallback(ctx, b, update.CallbackQuery, service)
			return
		}

		if update.Message == nil {
			return
		}

		if update.Message.Document != nil {
			handleDocument(ctx, b, update, service)
			return
		}

		if update.Message.Text == "" {
			return
		}

		text := strings.TrimSpace(update.Message.Text)
		if text == "" {
			return
		}

		fields := strings.Fields(text)
		if len(fields) == 0 {
			return
		}

		cmdWithOptionalBot := fields[0]
		cmd := strings.SplitN(cmdWithOptionalBot, "@", 2)[0]

		switch cmd {
		case "/i":
			handleInsert(ctx, b, update, service)
		case "/l":
			handleList(ctx, b, update, service)
		case "/c":
			handleCheck(ctx, b, update, service)
		case "/d":
			handleDelete(ctx, b, update, service)
		default:
			defaultHandler(ctx, b, update)
		}
	}))
	if err != nil {
		log.Fatalf("failed to create bot: %v", err)
	}

	commands := []models.BotCommand{
		{
			Command:     "i",
			Description: "Add & initialize tracking for a series",
		},
		{
			Command:     "l",
			Description: "List your tracked series",
		},
		{
			Command:     "c",
			Description: "Check a series for new episodes",
		},
		{
			Command:     "d",
			Description: "Delete a tracked series",
		},
		{
			Command:     "cookies",
			Description: "Update Netflix cookies by sending a JSON file",
		},
	}

	_, err = b.SetMyCommands(ctx, &bot.SetMyCommandsParams{
		Commands: commands,
	})

	if err != nil {
		log.Printf("Failed to set commands: %v", err)
	}

	startScheduler(ctx, service, b)

	log.Println("bot started")
	b.Start(ctx)
}

func defaultHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}

	text := "📺 <b>Bot theo dõi tập phim</b>\n\n" +
		"<b>Lệnh:</b>\n" +
		"• <code>/i &lt;link&gt; [max]</code> – thêm & khởi tạo theo dõi series (tuỳ chọn ghi đè tổng số tập)\n" +
		"• <code>/l [provider]</code> – liệt kê các series đang theo dõi (tuỳ chọn lọc theo nhà cung cấp)\n" +
		"• <code>/c &lt;link&gt;</code> – kiểm tra một series có tập mới hay không\n" +
		"• <code>/d &lt;link|id&gt;</code> – xoá theo dõi một series\n"

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:    update.Message.Chat.ID,
		Text:      text,
		ParseMode: models.ParseModeHTML,
	})

}

func handleInsert(ctx context.Context, b *bot.Bot, update *models.Update, service *SeriesService) {
	link := ""
	fields := strings.Fields(strings.TrimSpace(update.Message.Text))
	if len(fields) >= 2 {
		link = fields[1]
	}

	maxEpisodes := 0
	if len(fields) >= 3 {
		if v, err := strconv.Atoi(fields[2]); err == nil && v > 0 {
			maxEpisodes = v
		}
	}

	if link == "" {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:    update.Message.Chat.ID,
			Text:      "❗ Cách dùng: <code>/i &lt;link&gt; [max]</code>",
			ParseMode: models.ParseModeHTML,
		})
		return
	}

	msg, err := service.RegisterSeries(ctx, update.Message.Chat.ID, link, maxEpisodes)
	if err != nil {
		errText := escapeHTML(err.Error())
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:    update.Message.Chat.ID,
			Text:      "⚠️ Không thể đăng ký theo dõi series:\n<code>" + errText + "</code>",
			ParseMode: models.ParseModeHTML,
		})
		return
	}

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:    update.Message.Chat.ID,
		Text:      msg,
		ParseMode: models.ParseModeHTML,
		LinkPreviewOptions: &models.LinkPreviewOptions{
			IsDisabled: ptr.To(true),
		},
	})
}

func handleList(ctx context.Context, b *bot.Bot, update *models.Update, service *SeriesService) {
	providerFilter := ""
	if update.Message != nil {
		fields := strings.Fields(strings.TrimSpace(update.Message.Text))
		if len(fields) >= 2 {
			providerFilter = strings.ToLower(fields[1])
		}
	}

	list, err := service.ListSeries(ctx, update.Message.Chat.ID)
	if err != nil {
		errText := escapeHTML(err.Error())
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:    update.Message.Chat.ID,
			Text:      "⚠️ Không thể lấy danh sách series:\n<code>" + errText + "</code>",
			ParseMode: models.ParseModeHTML,
		})
		return
	}

	if providerFilter != "" {
		filtered := make([]Series, 0, len(list))
		for _, s := range list {
			if strings.EqualFold(s.Provider, providerFilter) {
				filtered = append(filtered, s)
			}
		}
		list = filtered
	}

	if len(list) == 0 {
		text := "📭 Bạn chưa theo dõi series nào.\nDùng <code>/i &lt;link&gt;</code> để thêm series."
		if providerFilter != "" {
			text = fmt.Sprintf("📭 Không tìm thấy series nào cho nhà cung cấp <code>%s</code>.", escapeHTML(providerFilter))
		}
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:    update.Message.Chat.ID,
			Text:      text,
			ParseMode: models.ParseModeHTML,
		})
		return
	}

	for _, s := range list {
		text := formatSeriesItem(s)

		replyMarkup := &models.InlineKeyboardMarkup{
			InlineKeyboard: [][]models.InlineKeyboardButton{
				{
					{
						Text:         "🔄 Refresh",
						CallbackData: fmt.Sprintf("check:%d", s.ID),
					},
					{
						Text:         "🗑 Delete",
						CallbackData: fmt.Sprintf("delete:%d", s.ID),
					},
				},
			},
		}

		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:      update.Message.Chat.ID,
			Text:        text,
			ParseMode:   models.ParseModeHTML,
			ReplyMarkup: replyMarkup,
			LinkPreviewOptions: &models.LinkPreviewOptions{
				IsDisabled: ptr.To(true),
			},
		})
	}
}

func handleCheck(ctx context.Context, b *bot.Bot, update *models.Update, service *SeriesService) {
	fields := strings.Fields(strings.TrimSpace(update.Message.Text))
	if len(fields) < 2 {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:    update.Message.Chat.ID,
			Text:      "❗ Cách dùng: <code>/c &lt;link|id&gt;</code>",
			ParseMode: models.ParseModeHTML,
		})
		return
	}

	arg := fields[1]
	chatID := update.Message.Chat.ID

	if id, err := strconv.ParseInt(arg, 10, 64); err == nil {
		msg, err := service.CheckSeriesByID(ctx, chatID, id)
		if err != nil {
			errText := escapeHTML(err.Error())
			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID:    chatID,
				Text:      "⚠️ Không thể kiểm tra series này:\n<code>" + errText + "</code>",
				ParseMode: models.ParseModeHTML,
			})
			return
		}

		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:    chatID,
			Text:      msg,
			ParseMode: models.ParseModeHTML,
		})
		return
	}

	msg, err := service.CheckSeries(ctx, chatID, arg)
	if err != nil {
		errText := escapeHTML(err.Error())
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:    chatID,
			Text:      "⚠️ Không thể kiểm tra link này:\n<code>" + errText + "</code>",
			ParseMode: models.ParseModeHTML,
		})
		return
	}

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:    chatID,
		Text:      msg,
		ParseMode: models.ParseModeHTML,
		LinkPreviewOptions: &models.LinkPreviewOptions{
			IsDisabled: ptr.To(true),
		},
	})
}

func handleDelete(ctx context.Context, b *bot.Bot, update *models.Update, service *SeriesService) {
	fields := strings.Fields(strings.TrimSpace(update.Message.Text))
	if len(fields) < 2 {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:    update.Message.Chat.ID,
			Text:      "❗ Cách dùng: <code>/d &lt;link|id&gt;</code>",
			ParseMode: models.ParseModeHTML,
		})
		return
	}

	arg := fields[1]
	chatID := update.Message.Chat.ID

	if id, err := strconv.ParseInt(arg, 10, 64); err == nil {
		msg, err := service.DeleteSeriesByID(ctx, chatID, id)
		if err != nil {
			errText := escapeHTML(err.Error())
			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID:    chatID,
				Text:      "⚠️ Không thể xoá series này:\n<code>" + errText + "</code>",
				ParseMode: models.ParseModeHTML,
			})
			return
		}

		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:    chatID,
			Text:      msg,
			ParseMode: models.ParseModeHTML,
		})
		return
	}

	msg, err := service.DeleteSeries(ctx, chatID, arg)
	if err != nil {
		errText := escapeHTML(err.Error())
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:    chatID,
			Text:      "⚠️ Không thể xoá series này:\n<code>" + errText + "</code>",
			ParseMode: models.ParseModeHTML,
		})
		return
	}

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:    chatID,
		Text:      msg,
		ParseMode: models.ParseModeHTML,
	})
}

func handleDocument(ctx context.Context, b *bot.Bot, update *models.Update, service *SeriesService) {
	if !strings.HasPrefix(update.Message.Caption, "/cookies") {
		return
	}

	doc := update.Message.Document
	if !strings.HasSuffix(strings.ToLower(doc.FileName), ".json") {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:    update.Message.Chat.ID,
			Text:      "⚠️ Vui lòng gửi file JSON kèm caption <code>/cookies</code>.",
			ParseMode: models.ParseModeHTML,
		})
		return
	}

	file, err := b.GetFile(ctx, &bot.GetFileParams{FileID: doc.FileID})
	if err != nil {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   "⚠️ Không thể lấy file: " + err.Error(),
		})
		return
	}

	content, err := downloadFile(file.FilePath, os.Getenv("TELEGRAM_BOT_TOKEN"))
	if err != nil {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   "⚠️ Không thể tải file: " + err.Error(),
		})
		return
	}

	cookies, err := parseCookie(content)
	if err != nil {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   "⚠️ Không thể đọc cookies: " + err.Error(),
		})
		return
	}

	if len(cookies) == 0 {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   "⚠️ Không tìm thấy cookies Netflix hợp lệ trong file.",
		})
		return
	}

	for _, p := range service.registry.GetProviders() {
		if np, ok := p.(*services.NetflixProvider); ok {
			np.SetCookies(cookies)
			break
		}
	}

	// Also save to disk for persistence
	if err := os.WriteFile(os.Getenv("COOKIES_FILE"), content, 0644); err != nil {
		log.Printf("Failed to save cookies to disk: %v", err)
	}

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   fmt.Sprintf("✅ Đã cập nhật thành công %d cookies Netflix.", len(cookies)),
	})
}

func downloadFile(filePath string, token string) ([]byte, error) {
	url := fmt.Sprintf("https://api.telegram.org/file/bot%s/%s", token, filePath)
	resp, err := services.HTTP().R().Get(url)
	if err != nil {
		return nil, err
	}
	return resp.ToBytes()
}

func handleCallback(ctx context.Context, b *bot.Bot, cq *models.CallbackQuery, service *SeriesService) {
	data := cq.Data
	if strings.HasPrefix(data, "check:") {
		idStr := strings.TrimPrefix(data, "check:")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			errText := escapeHTML(err.Error())
			chatID := cq.From.ID
			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID:    chatID,
				Text:      "⚠️ ID series không hợp lệ:\n<code>" + errText + "</code>",
				ParseMode: models.ParseModeHTML,
			})
			return
		}

		chatID := cq.From.ID
		msg, err := service.CheckSeriesByID(ctx, chatID, id)
		if err != nil {
			errText := escapeHTML(err.Error())
			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID:    chatID,
				Text:      "⚠️ Không thể kiểm tra series này:\n<code>" + errText + "</code>",
				ParseMode: models.ParseModeHTML,
			})
			return
		}

		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:    chatID,
			Text:      msg,
			ParseMode: models.ParseModeHTML,
		})
		return
	}

	if strings.HasPrefix(data, "delete:") {
		idStr := strings.TrimPrefix(data, "delete:")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			errText := escapeHTML(err.Error())
			chatID := cq.From.ID
			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID:    chatID,
				Text:      "⚠️ ID series không hợp lệ:\n<code>" + errText + "</code>",
				ParseMode: models.ParseModeHTML,
			})
			return
		}

		chatID := cq.From.ID
		msg, err := service.DeleteSeriesByID(ctx, chatID, id)
		if err != nil {
			errText := escapeHTML(err.Error())
			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID:    chatID,
				Text:      "⚠️ Không thể xoá series này:\n<code>" + errText + "</code>",
				ParseMode: models.ParseModeHTML,
			})
			return
		}

		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:    chatID,
			Text:      msg,
			ParseMode: models.ParseModeHTML,
		})
		return
	}
}
