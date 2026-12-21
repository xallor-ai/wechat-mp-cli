package cmd

import (
	"fmt"
	"strings"
)

func init() {

	operationChecks["ops quota get"] = func(p map[string]any) error {
		value := p["cgi_path"].(string)
		if !strings.HasPrefix(value, "/") || strings.HasPrefix(value, "//") || strings.ContainsAny(value, "?# ") {
			return fmt.Errorf("expected API path without host or query")
		}
		return nil
	}
	operationChecks["shortcode generate"] = func(p map[string]any) error {
		if len(p["long_data"].(string)) > 4096 {
			return fmt.Errorf("--long-data exceeds 4096 bytes")
		}
		return nil
	}

}
