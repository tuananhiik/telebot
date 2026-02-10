package services

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
)

var netflixIDRegex = regexp.MustCompile(`(?:jbv=|/watch/|/title/)(\d{8})`)

type NetflixResponse struct {
	Version string `json:"version,omitempty"`
	Video   struct {
		Seasons []struct {
			Year      int    `json:"year,omitempty"`
			ShortName string `json:"shortName,omitempty"`
			LongName  string `json:"longName,omitempty"`
			Title     string `json:"title,omitempty"`
			ID        int    `json:"id,omitempty"`
			Seq       int    `json:"seq,omitempty"`
			Episodes  []struct {
				Start     int64  `json:"start,omitempty"`
				End       int64  `json:"end,omitempty"`
				Synopsis  string `json:"synopsis,omitempty"`
				EpisodeID int    `json:"episodeId,omitempty"`
			} `json:"episodes,omitempty"`
		} `json:"seasons,omitempty"`
	} `json:"video,omitempty"`
}

type NetflixProvider struct {
	Cookies []*http.Cookie
}

func (p *NetflixProvider) Name() string { return "netflix" }

func (p *NetflixProvider) SetCookies(cookies []*http.Cookie) {
	p.Cookies = cookies
}

func (p *NetflixProvider) CanHandle(link string) bool {
	return hostContains(link, "netflix.com")
}

func (p *NetflixProvider) FetchEpisodeInfo(ctx context.Context, link string) (EpisodeInfo, error) {

	if p.Cookies == nil || len(p.Cookies) == 0 {
		return EpisodeInfo{}, fmt.Errorf("Netflix: %w (vui lòng cập nhật cookies bằng cách gửi file JSON kèm caption /cookies)", ErrCookiesMissing)
	}

	id, err := p.extractNetflixID(link)
	if err != nil {
		return EpisodeInfo{}, fmt.Errorf("Netflix: không tìm thấy ID phim trong link: %w", ErrLinkInvalid)
	}

	var resp NetflixResponse
	httpResp, err := HTTP().R().
		SetContext(ctx).
		SetQueryParams(map[string]string{
			"movieid":                     id,
			"drmSystem":                   "widevine",
			"isWatchlistEnabled":          "false",
			"isShortformEnabled":          "false",
			"isVolatileBillboardsEnabled": "true",
			"languages":                   "en-US",
		}).
		SetCookies(p.Cookies...).SetSuccessResult(&resp).Get("https://www.netflix.com/nq/website/memberapi/release/metadata")

	if httpResp != nil && httpResp.StatusCode == http.StatusUnauthorized {
		return EpisodeInfo{}, fmt.Errorf("Netflix: %w (vui lòng cập nhật cookies mới bằng cách gửi file JSON kèm caption /cookies)", ErrCookiesExpired)
	}

	if err != nil {
		return EpisodeInfo{}, fmt.Errorf("Netflix: lỗi khi gọi API: %w", err)
	}

	seasons := resp.Video.Seasons
	if len(seasons) == 0 {
		return EpisodeInfo{}, fmt.Errorf("Netflix: không tìm thấy thông tin mùa phim: %w", ErrNotFound)
	}
	item := seasons[len(seasons)-1]

	title := item.Title
	if title == "" {
		title = fmt.Sprintf("Netflix Series (ID: %s)", id)
	}

	return EpisodeInfo{
		Title:          title,
		CurrentEpisode: len(item.Episodes),
		TotalEpisodes:  0,
	}, nil
}

func (p *NetflixProvider) extractNetflixID(url string) (string, error) {
	m := netflixIDRegex.FindStringSubmatch(url)
	if len(m) < 2 {
		return "", errors.New("netflix id not found")
	}
	return m[1], nil
}
