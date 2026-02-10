package services

import (
	"context"
	"fmt"
	"github.com/tidwall/gjson"
)

type IQIYIProvider struct{}

func (p *IQIYIProvider) Name() string { return "iq" }

func (p *IQIYIProvider) CanHandle(link string) bool {
	return hostContains(link, "iq.com")
}

func (p *IQIYIProvider) FetchEpisodeInfo(ctx context.Context, link string) (EpisodeInfo, error) {

	r, err := HTTP().R().
		SetHeader("Cookie", "mod=vn; lang=vi_vn;").
		SetContext(ctx).Get(link)

	if err != nil {
		return EpisodeInfo{}, fmt.Errorf("iQIYI: không thể truy cập đường dẫn: %w", err)
	}

	htmlContent, err := r.ToBytes()
	if err != nil {
		return EpisodeInfo{}, fmt.Errorf("iQIYI: không thể đọc dữ liệu phản hồi: %w", err)
	}

	script, err := GetScriptID(htmlContent, "__NEXT_DATA__")
	if err != nil {
		return EpisodeInfo{}, fmt.Errorf("iQIYI: không tìm thấy dữ liệu phim (NEXT_DATA): %w", ErrParsingFailed)
	}

	videoAlbumInfo := gjson.Get(script, "props.initialState.album.videoAlbumInfo")
	if !videoAlbumInfo.Exists() {
		return EpisodeInfo{}, fmt.Errorf("iQIYI: dữ liệu thông tin phim không tồn tại: %w", ErrNotFound)
	}

	title := videoAlbumInfo.Get("name").String()
	current := int(videoAlbumInfo.Get("maxOrder").Int())
	total := int(videoAlbumInfo.Get("originalTotal").Int())

	if title == "" {
		return EpisodeInfo{}, fmt.Errorf("iQIYI: không tìm thấy tiêu đề phim: %w", ErrParsingFailed)
	}

	return EpisodeInfo{
		Title:          title,
		CurrentEpisode: current,
		TotalEpisodes:  total,
	}, nil
}
