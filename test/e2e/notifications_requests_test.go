package e2e

import (
	"strings"
	"testing"
)

func TestNotificationsRequests(t *testing.T) {
	checkOfficialRequests(t, []officialRequest{
		{"subscription", "/cgi-bin/message/subscribe/bizsend", `{"touser":"A","template_id":"T","data":{"thing1":{"value":"hi"}},"lang":"zh_CN","miniprogram_state":"formal"}`, `{"touser":"A","template_id":"T","data":{"thing1":{"value":"hi"}},"lang":"zh_CN","miniprogram_state":"formal"}`, []string{"message", "subscription", "send", "--json-file"}, true},
		{"add", "/wxaapi/newtmpl/addtemplate", `{"tid":"123","kidList":[1,2],"sceneDesc":"test"}`, `{"tid":"123","kidList":[1,2],"sceneDesc":"test"}`, []string{"message", "subscription", "add", "--json-file"}, true},
		{"send", "/cgi-bin/message/template/send", `{"template_id":"T","touser":"A","data":{"thing1":{"value":"hi"}}}`, `{"template_id":"T","touser":"A","data":{"thing1":{"value":"hi"}}}`, []string{"message", "template", "send", "--json-file"}, true},
	})
}

func TestNotificationsUnsafeRequests(t *testing.T) {
	home := t.TempDir()
	for _, tc := range []struct {
		args    []string
		payload string
	}{
		{[]string{"message", "subscription", "send", "--json-file"}, `{"touser":"A","template_id":"T","data":{"thing1":null}}`},
		{[]string{"message", "subscription", "add", "--json-file"}, `{"tid":"1","kidList":[1,2]}`},
		{[]string{"message", "subscription", "add", "--json-file"}, `{"tid":"1","kidList":[1,"two"],"sceneDesc":"test"}`},
		{[]string{"message", "subscription", "add", "--json-file"}, `{"tid":"1","kidList":[1],"sceneDesc":"test"}`},
	} {
		path := writeFile(t, home, "invalid.json", tc.payload)
		r := runCLI(home, nil, append(tc.args, path, "--dry-run", "--dangerous")...)
		if e := decodeEnvelope(t, r.Stdout); e.Error == nil || e.Error.Code != "E_VALIDATION" || strings.Contains(r.Stdout+r.Stderr, "DO_NOT_PRINT") {
			t.Errorf("unsafe or accepted input for %v", tc.args)
		}
	}
}

func TestNotificationsInvalidRequests(t *testing.T) {
	home := t.TempDir()
	for _, args := range [][]string{
		{"message", "subscription", "titles", "--ids", "1", "--start", "0", "--limit", "31"},
	} {
		r := runCLI(home, nil, append(args, "--dangerous", "--dry-run")...)
		if e := decodeEnvelope(t, r.Stdout); e.Error == nil || e.Error.Code != "E_VALIDATION" {
			t.Fatalf("%v: %s", args, r.Stdout)
		}
	}
}
