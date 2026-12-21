package cmd

import (
	"fmt"
)

func init() {

	operationChecks["message custom send"] = func(p map[string]any) error {
		kind, _ := p["msgtype"].(string)
		content, _ := p[kind].(map[string]any)
		return validateCustomerMessage(kind, content)
	}
	operationChecks["message custom typing"] = func(p map[string]any) error {
		if p["command"] != "Typing" && p["command"] != "CancelTyping" {
			return fmt.Errorf("expected Typing or CancelTyping")
		}
		return nil
	}

}
