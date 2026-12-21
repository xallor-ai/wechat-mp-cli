package e2e

import (
	"strings"
	"testing"
)

func TestOpsRequests(t *testing.T) {
	checkOfficialRequests(t, []officialRequest{
		{"query", "/cgi-bin/openapi/quota/get", `{"cgi_path":"/cgi-bin/menu/get"}`, "", []string{"ops", "quota", "get", "--cgi-path", "/cgi-bin/menu/get"}, false},
		{"generate", "/cgi-bin/shorten/gen", `{"long_data":"test","expire_seconds":90}`, "", []string{"shortcode", "generate", "--long-data", "test", "--expire-seconds", "90"}, true},
		{"fetch", "/cgi-bin/shorten/fetch", `{"short_key":"key"}`, "", []string{"shortcode", "fetch", "--short-key", "key"}, false},
		{"quota", "/cgi-bin/clear_quota", `{"appid":"wx-test-app"}`, "", []string{"ops", "quota", "clear"}, true},
	})
}

func TestOpsInputLimits(t *testing.T) {
	home := t.TempDir()
	for _, args := range [][]string{
		{"ops", "quota", "get", "--cgi-path", "https://api.weixin.qq.com/cgi-bin/menu/get"},
		{"ops", "quota", "get", "--cgi-path", "cgi-bin/menu/get"},
		{"shortcode", "generate", "--long-data", strings.Repeat("a", 4097), "--expire-seconds", "90", "--dangerous", "--dry-run"},
		{"shortcode", "generate", "--long-data", strings.Repeat("中", 1366), "--expire-seconds", "90", "--dangerous", "--dry-run"},
	} {
		r := runCLI(home, nil, args...)
		if e := decodeEnvelope(t, r.Stdout); e.Error == nil || e.Error.Code != "E_VALIDATION" {
			t.Fatal("expected validation error")
		}
	}
	decodeOK(t, runCLI(home, nil, "shortcode", "generate", "--long-data", strings.Repeat("a", 4096), "--expire-seconds", "90", "--dangerous", "--dry-run"))
}
