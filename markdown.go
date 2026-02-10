package main

import "html"

func escapeHTML(s string) string {
	return html.EscapeString(s)
}
