package cmd

import (
	"fmt"
)

func init() {

	operationChecks["user remark"] = func(p map[string]any) error {
		if len(p["remark"].(string)) >= 30 {
			return fmt.Errorf("--remark must be less than 30 bytes")
		}
		return nil
	}

}
