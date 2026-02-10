package services

import (
	"context"
	"fmt"
	"net/url"
	"path"
	"strconv"
	"strings"
)

type VieONResponse struct {
	ID             string `json:"id,omitempty"`
	GroupID        string `json:"group_id,omitempty"`
	KnownAs        string `json:"known_as,omitempty"`
	Type           int    `json:"type,omitempty"`
	Title          string `json:"title,omitempty"`
	Episode        int    `json:"episode,omitempty"`
	CurrentEpisode string `json:"current_episode,omitempty"`
}
type VieONProvider struct{}

func (p *VieONProvider) Name() string { return "vieon" }

func (p *VieONProvider) CanHandle(link string) bool {
	return hostContains(link, "vieon.vn")
}

func (p *VieONProvider) FetchEpisodeInfo(ctx context.Context, link string) (EpisodeInfo, error) {
	slug, err := p.extractSlug(link)
	if err != nil {
		return EpisodeInfo{}, fmt.Errorf("VieON: đường dẫn không đúng định dạng: %w", ErrLinkInvalid)
	}

	var resp VieONResponse
	_, err = HTTP().R().
		SetContext(ctx).
		SetSuccessResult(&resp).
		SetFormData(map[string]string{
			"entity_slug": slug,
		}).
		Post("https://api.vieon.vn/backend/cm/v5/slug/content")

	if err != nil {
		return EpisodeInfo{}, fmt.Errorf("VieON: không thể gọi API lấy thông tin: %w", err)
	}

	if resp.Title == "" {
		return EpisodeInfo{}, fmt.Errorf("VieON: không tìm thấy phim hoặc dữ liệu trống: %w", ErrNotFound)
	}

	current, err := strconv.Atoi(resp.CurrentEpisode)
	if err != nil {
		return EpisodeInfo{}, fmt.Errorf("VieON: lỗi đọc số tập hiện tại (%s): %w", resp.CurrentEpisode, ErrParsingFailed)
	}

	return EpisodeInfo{
		Title:          resp.Title,
		CurrentEpisode: current,
		TotalEpisodes:  resp.Episode,
	}, nil
}

func (p *VieONProvider) extractSlug(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	base := path.Base(u.Path)
	slug := strings.TrimSuffix(base, ".html")
	return slug, nil
}
