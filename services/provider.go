package services

import (
	"context"
	"strings"
)

type EpisodeInfo struct {
	Title          string
	CurrentEpisode int
	TotalEpisodes  int
}

type Provider interface {
	Name() string
	CanHandle(link string) bool
	FetchEpisodeInfo(ctx context.Context, link string) (EpisodeInfo, error)
}

type ProviderRegistry struct {
	providers []Provider
}

func NewProviderRegistry(providers ...Provider) *ProviderRegistry {
	return &ProviderRegistry{providers: providers}
}

func (r *ProviderRegistry) FindProvider(link string) Provider {
	for _, p := range r.providers {
		if p.CanHandle(link) {
			return p
		}
	}
	return nil
}

func (r *ProviderRegistry) GetProviders() []Provider {
	return r.providers
}

func hostContains(link string, needles ...string) bool {
	l := strings.ToLower(link)
	for _, n := range needles {
		if strings.Contains(l, strings.ToLower(n)) {
			return true
		}
	}
	return false
}
