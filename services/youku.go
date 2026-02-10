package services

import (
	"context"
	"fmt"
	"github.com/tidwall/gjson"
)

const (
	pattern = `window.__USE_SSR__=true;window.__USESSR__=true;window.__INITIAL_DATA__ =(.*?});`
)

type YoukuProvider struct{}

func (p *YoukuProvider) Name() string { return "youku" }

func (p *YoukuProvider) CanHandle(link string) bool {
	return hostContains(link, "youku.tv")
}

func (p *YoukuProvider) FetchEpisodeInfo(ctx context.Context, link string) (EpisodeInfo, error) {
	resp, err := HTTP().R().
		SetHeader("Cookie", "mod=vn; lang=vi_vn;").
		SetContext(ctx).
		Get(link)
	if err != nil {
		return EpisodeInfo{}, fmt.Errorf("Youku: không thể truy cập đường dẫn: %w", err)
	}

	html, err := resp.ToBytes()
	if err != nil {
		return EpisodeInfo{}, fmt.Errorf("Youku: không thể đọc dữ liệu phản hồi: %w", err)
	}

	initData, err := GetScriptRegex(html, pattern)
	if err != nil {
		return EpisodeInfo{}, fmt.Errorf("Youku: không tìm thấy dữ liệu khởi tạo trên trang: %w", ErrParsingFailed)
	}

	extra := gjson.Get(initData, "data.model.detail.data.data.extra")
	if !extra.Exists() {
		return EpisodeInfo{}, fmt.Errorf("Youku: thiếu trường dữ liệu extra: %w", ErrParsingFailed)
	}

	title := extra.Get("showName").String()
	current := int(extra.Get("episodeLast").Int())
	total := int(extra.Get("episodeTotal").Int())
	if title == "" {
		return EpisodeInfo{}, fmt.Errorf("Youku: không tìm thấy tiêu đề phim: %w", ErrParsingFailed)
	}

	return EpisodeInfo{
		Title:          title,
		CurrentEpisode: current,
		TotalEpisodes:  total,
	}, nil
}
