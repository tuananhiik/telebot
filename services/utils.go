package services

import (
	"bytes"
	"fmt"
	"github.com/PuerkitoBio/goquery"
	"github.com/samber/lo"
	"regexp"
)

func GetScriptID(input []byte, targetType string) (string, error) {
	doc, err := getDoc(input)
	if err != nil {
		return "", err
	}
	var text string
	doc.Find("script").Each(func(index int, element *goquery.Selection) {
		if attr, exists := element.Attr("id"); exists && attr == targetType {
			text = element.Text()
			return
		}
	})
	if lo.IsEmpty(text) {
		return "", fmt.Errorf("unable to find script")
	}
	return text, nil
}

func GetScriptRegex(data []byte, pattern string) (string, error) {
	doc, err := getDoc(data)
	if err != nil {
		return "", err
	}
	var text string
	doc.Find("script").Each(func(_ int, script *goquery.Selection) {
		scriptContents := script.Text()
		re := regexp.MustCompile(pattern)
		match := re.FindStringSubmatch(scriptContents)
		if len(match) > 1 {
			text = match[1]
		}
	})
	if lo.IsEmpty(text) {
		return "", fmt.Errorf("unable to find script")
	}
	return text, nil
}

func getDoc(resp []byte) (*goquery.Document, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewBuffer(resp))
	if err != nil {
		return nil, err
	}
	return doc, nil
}
