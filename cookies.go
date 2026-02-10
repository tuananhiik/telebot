package main

import (
	"encoding/json"
	"net/http"
	"os"
)

type browserCookie struct {
	URL     string `json:"url"`
	Cookies []struct {
		Domain         string  `json:"domain"`
		ExpirationDate float64 `json:"expirationDate"`
		HostOnly       bool    `json:"hostOnly"`
		HTTPOnly       bool    `json:"httpOnly"`
		Name           string  `json:"name"`
		Path           string  `json:"path"`
		SameSite       string  `json:"sameSite"`
		Secure         bool    `json:"secure"`
		Session        bool    `json:"session"`
		StoreID        string  `json:"storeId"`
		Value          string  `json:"value"`
	} `json:"cookies"`
}

func parseCookie(data []byte) ([]*http.Cookie, error) {
	var raw browserCookie
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	var cookies []*http.Cookie
	for _, c := range raw.Cookies {
		cookies = append(cookies, &http.Cookie{
			Name:     c.Name,
			Value:    c.Value,
			Path:     c.Path,
			Domain:   c.Domain,
			Secure:   c.Secure,
			HttpOnly: c.HTTPOnly,
		})
	}
	return cookies, nil
}

func parseCookiesFromFile(filename string) ([]*http.Cookie, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			if err := os.WriteFile(filename, []byte(""), 0644); err != nil {
				return nil, err
			}
			return []*http.Cookie{}, nil
		}
		return nil, err
	}

	if len(data) == 0 {
		return []*http.Cookie{}, nil
	}

	return parseCookie(data)
}
