package e2e

import (
	"testing"
)

func TestOpsRequests(t *testing.T) {
	checkOfficialRequests(t, []officialRequest{
		{"quota", "/cgi-bin/clear_quota", `{"appid":"wx-test-app"}`, "", []string{"ops", "quota", "clear"}, true},
	})
}
