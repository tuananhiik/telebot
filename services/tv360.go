package services

import (
	"context"
	"fmt"
	"github.com/tidwall/gjson"
)

type TV360Provider struct{}

func (p *TV360Provider) Name() string { return "tv360" }

func (p *TV360Provider) CanHandle(link string) bool {
	return hostContains(link, "tv360.vn")
}

func (p *TV360Provider) FetchEpisodeInfo(ctx context.Context, link string) (EpisodeInfo, error) {

	r, err := HTTP().R().
		SetContext(ctx).Get(link)

	if err != nil {
		return EpisodeInfo{}, fmt.Errorf("TV360: không thể truy cập đường dẫn: %w", err)
	}

	htmlContent, err := r.ToBytes()
	if err != nil {
		return EpisodeInfo{}, fmt.Errorf("TV360: không thể đọc dữ liệu phản hồi: %w", err)
	}

	script, err := GetScriptID(htmlContent, "__NEXT_DATA__")
	if err != nil {
		return EpisodeInfo{}, fmt.Errorf("TV360: không tìm thấy dữ liệu phim (NEXT_DATA): %w", ErrParsingFailed)
	}

	filmDetail := gjson.Get(script, "props.pageProps.filmDetail.detail")
	if !filmDetail.Exists() {
		return EpisodeInfo{}, fmt.Errorf("TV360: không tìm thấy thông tin phim: %w", ErrNotFound)
	}

	durationStr := filmDetail.Get("durationStr").String()
	cur, total, err := p.parseEpisode(durationStr)
	if err != nil {
		return EpisodeInfo{}, fmt.Errorf("TV360: không đọc được tiến độ tập (%s): %w", durationStr, ErrParsingFailed)
	}

	title := filmDetail.Get("name").String()
	if title == "" {
		return EpisodeInfo{}, fmt.Errorf("TV360: không tìm thấy tiêu đề phim: %w", ErrParsingFailed)
	}

	return EpisodeInfo{
		Title:          title,
		CurrentEpisode: cur,
		TotalEpisodes:  total,
	}, nil
}

func (p *TV360Provider) parseEpisode(s string) (current, total int, err error) {
	_, err = fmt.Sscanf(s, "%d/%d", &current, &total)
	return
}
