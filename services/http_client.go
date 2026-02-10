package services

import "github.com/imroc/req/v3"

var defaultHTTPClient = req.C().
	SetUserAgent("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/144.0.0.0 Safari/537.36")

func HTTP() *req.Client {
	return defaultHTTPClient
}
