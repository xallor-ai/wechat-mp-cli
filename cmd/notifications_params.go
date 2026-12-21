package cmd

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func init() {

	for _, name := range []string{"message template send", "message template subscribe", "message subscription send"} {
		operationChecks[name] = func(p map[string]any) error {
			data, _ := p["data"].(map[string]any)
			for _, item := range data {
				field, _ := item.(map[string]any)
				if value, _ := field["value"].(string); strings.TrimSpace(value) == "" {
					return fmt.Errorf("template fields require a nonempty value")
				}
			}
			return nil
		}
	}
	operationChecks["message subscription add"] = func(p map[string]any) error {
		if utf8.RuneCountInString(p["sceneDesc"].(string)) > 15 {
			return fmt.Errorf("sceneDesc exceeds 15 characters")
		}
		return nil
	}

}
