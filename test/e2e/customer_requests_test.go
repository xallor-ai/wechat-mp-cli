package e2e

import (
	"strings"
	"testing"
)

func TestCustomerRequests(t *testing.T) {
	checkOfficialRequests(t, []officialRequest{
		{"message", "/cgi-bin/message/custom/send", `{"touser":"A","msgtype":"text","text":{"content":"hi"}}`, `{"touser":"A","msgtype":"text","text":{"content":"hi"}}`, []string{"message", "custom", "send", "--json-file"}, true},
	})
}

func TestCustomerUnsafeRequests(t *testing.T) {
	home := t.TempDir()
	for _, tc := range []struct {
		args    []string
		payload string
	}{
		{[]string{"message", "custom", "send", "--json-file"}, `{"touser":"u","msgtype":"text","text":{"content":"ok","extra":[{"access_token":"DO_NOT_PRINT"}]}}`},
		{[]string{"message", "custom", "send", "--json-file"}, `{"touser":"u","msgtype":"text","appSecret":"DO_NOT_PRINT","text":{"content":"ok"}}`},
		{[]string{"message", "custom", "send", "--json-file"}, `{"touser":"u","msgtype":"text","text":{}}`},
	} {
		path := writeFile(t, home, "invalid.json", tc.payload)
		r := runCLI(home, nil, append(tc.args, path, "--dry-run", "--dangerous")...)
		if e := decodeEnvelope(t, r.Stdout); e.Error == nil || e.Error.Code != "E_VALIDATION" || strings.Contains(r.Stdout+r.Stderr, "DO_NOT_PRINT") {
			t.Errorf("unsafe or accepted input for %v", tc.args)
		}
	}
}

func TestCustomerInvalidRequests(t *testing.T) {
	home := t.TempDir()
	invalid := writeFile(t, home, "bad.json", `[{"title":"bad","content":"c","thumb_media_id":"i","cover_info":{"crop_percent_list":[{"ratio":"16_9","x1":"0","x2":"1","y1":"0","y2":"1"}]}}]`)
	for _, args := range [][]string{
		{"message", "custom", "send", "--json-file", invalid},
	} {
		r := runCLI(home, nil, append(args, "--dangerous", "--dry-run")...)
		if e := decodeEnvelope(t, r.Stdout); e.Error == nil || e.Error.Code != "E_VALIDATION" {
			t.Fatalf("%v: %s", args, r.Stdout)
		}
	}
}
