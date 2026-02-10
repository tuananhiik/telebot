package services

import (
	"context"
	"crypto/md5"
	"encoding/base64"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	fptAPIKey          = "6ea6d2a4e2d3a4bd5e275401aa086d"
	fptAPIPrefix       = "https://api.fptplay.net"
	fptAPISourceTmpl   = "/api/v7.1_w/content/vod/{id}"
	fptTokenTimeOffset = 10800
)

type FPTResponse struct {
	Status string `json:"status,omitempty"`
	Data   struct {
		ID             string `json:"id,omitempty"`
		Title          string `json:"title,omitempty"`
		TitleVie       string `json:"title_vie,omitempty"`
		EpisodeTotal   string `json:"episode_total,omitempty"`
		EpisodeCurrent string `json:"episode_current,omitempty"`
	} `json:"data,omitempty"`
}

type FPTPlayProvider struct{}

func (p *FPTPlayProvider) Name() string { return "fptplay" }

func (p *FPTPlayProvider) CanHandle(link string) bool {
	return hostContains(link, "fptplay.net", "fptplay")
}

func (p *FPTPlayProvider) FetchEpisodeInfo(ctx context.Context, link string) (EpisodeInfo, error) {

	id, err := p.extractID(link)
	if err != nil {
		return EpisodeInfo{}, fmt.Errorf("FPTPlay: đường dẫn không đúng định dạng: %w", ErrLinkInvalid)
	}

	path := strings.Replace(fptAPISourceTmpl, "{id}", id, 1)
	endpoint, err := p.getAPIWithSTToken(path)
	if err != nil {
		return EpisodeInfo{}, fmt.Errorf("FPTPlay: lỗi khi tạo endpoint API: %w", err)
	}

	var resp FPTResponse
	_, err = HTTP().R().
		SetContext(ctx).
		SetSuccessResult(&resp).
		Get(endpoint)

	if err != nil {
		return EpisodeInfo{}, fmt.Errorf("FPTPlay: không thể lấy thông tin từ máy chủ: %w", err)
	}

	if resp.Status != "" && resp.Status != "1" {
		return EpisodeInfo{}, fmt.Errorf("FPTPlay: máy chủ trả về lỗi (status=%s): %w", resp.Status, ErrProviderError)
	}

	current, err := strconv.Atoi(resp.Data.EpisodeCurrent)
	if err != nil {
		return EpisodeInfo{}, fmt.Errorf("FPTPlay: lỗi đọc số tập hiện tại (%s): %w", resp.Data.EpisodeCurrent, ErrParsingFailed)
	}

	total, err := strconv.Atoi(resp.Data.EpisodeTotal)
	if err != nil {
		return EpisodeInfo{}, fmt.Errorf("FPTPlay: lỗi đọc tổng số tập (%s): %w", resp.Data.EpisodeTotal, ErrParsingFailed)
	}

	return EpisodeInfo{
		Title:          resp.Data.TitleVie,
		CurrentEpisode: current,
		TotalEpisodes:  total,
	}, nil
}

func (p *FPTPlayProvider) extractID(link string) (string, error) {
	re := regexp.MustCompile(`https://fptplay\.vn/xem-video/[a-zA-Z0-9\-]+-([a-f0-9]+)`)
	m := re.FindStringSubmatch(link)
	if len(m) < 2 {
		return "", fmt.Errorf("invalid title URL")
	}
	return m[1], nil
}

func (p *FPTPlayProvider) getAPIWithSTToken(path string) (string, error) {
	ts := time.Now().Unix() + fptTokenTimeOffset
	tsStr := strconv.FormatInt(ts, 10)
	sum := md5.Sum([]byte(fptAPIKey + tsStr + path))
	encoded := base64.StdEncoding.EncodeToString(sum[:])
	encoded = strings.TrimRight(encoded, "=")
	encoded = strings.ReplaceAll(encoded, "+", "-")
	encoded = strings.ReplaceAll(encoded, "/", "_")
	stToken := encoded
	endpoint := fmt.Sprintf("%s%s?st=%s&e=%s&drm=1", fptAPIPrefix, path, stToken, tsStr)
	return endpoint, nil
}
