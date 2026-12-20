package e2e

import (
	"testing"
)

func TestMenuRequests(t *testing.T) {
	checkOfficialRequests(t, []officialRequest{
		{"match", "/cgi-bin/menu/trymatch", `{"user_id":"OPENID"}`, "", []string{"menu", "trymatch", "--user-id", "OPENID"}, false},
	})
}
