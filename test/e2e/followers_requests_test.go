package e2e

import (
	"strings"
	"testing"
)

func TestFollowersRequests(t *testing.T) {
	checkOfficialRequests(t, []officialRequest{
		{"remark", "/cgi-bin/user/info/updateremark", `{"openid":"a","remark":"vip"}`, "", []string{"user", "remark", "--openid", "a", "--remark", "vip"}, true},
		{"tags", "/cgi-bin/tags/getidlist", `{"openid":"a"}`, "", []string{"user", "tags", "--openid", "a"}, false},
		{"page", "/cgi-bin/tags/members/getblacklist", `{"begin_openid":"x"}`, "", []string{"user", "blacklist", "list", "--begin-openid", "x"}, false},
		{"unblock", "/cgi-bin/tags/members/batchunblacklist", `{"openid_list":["a"]}`, "", []string{"user", "blacklist", "remove", "--openid-list", "a"}, true},
		{"block", "/cgi-bin/tags/members/batchblacklist", `{"openid_list":["a","b"]}`, "", []string{"user", "blacklist", "add", "--openid-list", "a,b"}, true},
	})
}

func TestFollowersInvalidRequests(t *testing.T) {
	home := t.TempDir()
	ids := strings.Repeat("a,", 19) + "b"
	decodeOK(t, runCLI(home, nil, "user", "blacklist", "add", "--openid-list", ids, "--dangerous", "--dry-run"))
	for _, args := range [][]string{
		{"user", "blacklist", "add", "--openid-list", ids + ",c"},
		{"user", "remark", "--openid", "a", "--remark", strings.Repeat("字", 10)},
		{"user", "blacklist", "add", "--openid-list", "a,,b"},
	} {
		r := runCLI(home, nil, append(args, "--dangerous", "--dry-run")...)
		if e := decodeEnvelope(t, r.Stdout); e.Error == nil || e.Error.Code != "E_VALIDATION" {
			t.Fatalf("%v: %s", args, r.Stdout)
		}
	}
}
