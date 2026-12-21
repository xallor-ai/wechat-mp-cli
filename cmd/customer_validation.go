package cmd

import (
	"fmt"
	"strings"
)

func validateCustomerMessage(kind string, body map[string]any) error {
	fields := map[string]string{
		"text": "content", "image": "media_id", "voice": "media_id", "mpnews": "media_id",
		"video": "media_id thumb_media_id", "music": "title description musicurl thumb_media_id",
		"wxcard": "card_id", "miniprogrampage": "title appid pagepath thumb_media_id",
		"mpnewsarticle": "article_id", "link": "title url",
	}
	required, known := fields[kind]
	items := []any{body}
	switch kind {
	case "msgmenu":
		items, _ = body["list"].([]any)
		if len(items) == 0 {
			return fmt.Errorf("msgmenu.list is required")
		}
		required = "id content"
	case "news":
		items, _ = body["articles"].([]any)
		if len(items) != 1 {
			return fmt.Errorf("news requires exactly one article")
		}
		required = "title description picurl url"
	default:
		if !known {
			return fmt.Errorf("unknown customer message type")
		}
	}
	for _, item := range items {
		obj, _ := item.(map[string]any)
		for _, field := range strings.Fields(required) {
			value, _ := obj[field].(string)
			if strings.TrimSpace(value) == "" {
				return fmt.Errorf("%s.%s is required", kind, field)
			}
		}
	}
	return nil
}
