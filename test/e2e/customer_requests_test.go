package e2e

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestCustomerRequests(t *testing.T) {
	checkOfficialRequests(t, []officialRequest{
		{"delete", "/customservice/kfaccount/del", `{"kf_account":"agent@wx"}`, "", []string{"customer", "delete", "--kf-account", "agent@wx"}, true},
		{"message", "/cgi-bin/message/custom/send", `{"touser":"A","msgtype":"text","text":{"content":"hi"}}`, `{"touser":"A","msgtype":"text","text":{"content":"hi"}}`, []string{"message", "custom", "send", "--json-file"}, true},
	})
}

func TestCustomerUnsafeRequests(t *testing.T) {
	home := t.TempDir()
	for _, tc := range []struct {
		args    []string
		payload string
	}{
		{[]string{"message", "custom", "send", "--json-file"}, `{"touser":"A","msgtype":"news","news":{"articles":[null]}}`},
		{[]string{"message", "custom", "send", "--json-file"}, `{"touser":"A","msgtype":"video","video":{"media_id":"m"}}`},
		{[]string{"message", "custom", "send", "--json-file"}, `{"touser":"u","msgtype":"image","image":{"media_id":null}}`},
		{[]string{"message", "custom", "send", "--json-file"}, `{"touser":"u","msgtype":"bogus","bogus":{"x":1}}`},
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

func TestCustomerAvatar(t *testing.T) {
	home := t.TempDir()
	file := writePNG(t, home)
	calls := make(chan string, 3)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/cgi-bin/stable_token" {
			fmt.Fprint(w, `{"access_token":"tok","expires_in":7200}`)
			return
		}
		f, h, err := r.FormFile("media")
		if err != nil {
			t.Error(err)
			return
		}
		defer func() { _ = f.Close() }()
		if r.Method != "POST" || r.URL.Path != "/customservice/kfaccount/uploadheadimg" || r.URL.Query().Get("kf_account") != "a+b@wx" || r.URL.Query().Get("access_token") != "tok" || h.Filename != "avatar.png" {
			t.Error("bad multipart request")
		}
		calls <- h.Filename
		fmt.Fprint(w, `{"errcode":0}`)
	}))
	defer srv.Close()
	env := map[string]string{"WECHAT_MP_CLI_API_BASE": srv.URL}
	args := []string{"customer", "avatar", "--kf-account", "a+b@wx", "--avatar", file, "--dangerous"}
	dry := decodeOK(t, runCLI(home, env, append(args, "--dry-run")...))
	if len(calls) != 0 {
		t.Fatal("preview wrote avatar")
	}
	decodeOK(t, runCLI(home, env, append(args, "--confirm", dry["confirm_token"].(string))...))
	if len(calls) != 1 {
		t.Fatal("expected one upload")
	}
	if err := os.WriteFile(file, []byte("not an image"), 0600); err != nil {
		t.Fatal(err)
	}
	if runCLI(home, env, append(args, "--dry-run")...).ExitCode == 0 {
		t.Fatal("accepted invalid image")
	}
}
