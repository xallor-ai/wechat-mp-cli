package cmd

import (
	"fmt"
)

func init() {

	operationChecks["draft product-card"] = func(p map[string]any) error {
		t, c := p["article_type"], p["card_type"]
		if t != "news" && t != "newspic" || t == "news" && c == 3 || t == "newspic" && c == 0 {
			return fmt.Errorf("invalid card type for the article type")
		}
		return nil
	}

}
