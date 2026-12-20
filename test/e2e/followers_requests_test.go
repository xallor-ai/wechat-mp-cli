package e2e

import (
	"testing"
)

func TestFollowersRequests(t *testing.T) {
	checkOfficialRequests(t, []officialRequest{
		{"block", "/cgi-bin/tags/members/batchblacklist", `{"openid_list":["a","b"]}`, "", []string{"user", "blacklist", "add", "--openid-list", "a,b"}, true},
	})
}

func TestFollowersInvalidRequests(t *testing.T) {
	home := t.TempDir()
	for _, args := range [][]string{
		{"user", "blacklist", "add", "--openid-list", "a,,b"},
	} {
		r := runCLI(home, nil, append(args, "--dangerous", "--dry-run")...)
		if e := decodeEnvelope(t, r.Stdout); e.Error == nil || e.Error.Code != "E_VALIDATION" {
			t.Fatalf("%v: %s", args, r.Stdout)
		}
	}
}
