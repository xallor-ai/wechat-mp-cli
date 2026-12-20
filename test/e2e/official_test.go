package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOfficialRequests(t *testing.T) {
	news := `{"title":"one","content":"text","thumb_media_id":"cover","product_info":{"footer_product_info":{"product_key":"KEY"}}}`
	pic := `{"title":"two","article_type":"newspic","content":"caption","image_info":{"image_list":[{"image_media_id":"img"}]},"cover_info":{"crop_percent_list":[{"ratio":"16_9","x1":"0","y1":"0.15","x2":"1","y2":"0.85"}]}}`
	for _, tc := range []struct {
		name, path, body, file string
		args                   []string
		write                  bool
	}{
		{"create", "/cgi-bin/draft/add", `{"articles":[` + news + "," + pic + "]}", "[" + news + "," + pic + "]", []string{"draft", "create", "--articles-file"}, true},
		{"update", "/cgi-bin/draft/update", `{"articles":` + pic + `,"media_id":"draft","index":1}`, pic, []string{"draft", "update", "--media-id", "draft", "--index", "1", "--article-file"}, true},
		{"speed", "/cgi-bin/message/mass/speed/set", `{"speed":0}`, "", []string{"message", "mass", "speed-set", "--speed", "0"}, true},
		{"product", "/channels/ec/service/product/getcardinfo", `{"product_id":"123","article_type":"news","card_type":0}`, "", []string{"draft", "product-card", "--product-id", "123", "--article-type", "news", "--card-type", "0"}, false},
		{"quota", "/cgi-bin/clear_quota", `{"appid":"wx-test-app"}`, "", []string{"ops", "quota", "clear"}, true},
		{"block", "/cgi-bin/tags/members/batchblacklist", `{"openid_list":["a","b"]}`, "", []string{"user", "blacklist", "add", "--openid-list", "a,b"}, true},
		{"message", "/cgi-bin/message/custom/send", `{"touser":"A","msgtype":"text","text":{"content":"hi"}}`, `{"touser":"A","msgtype":"text","text":{"content":"hi"}}`, []string{"message", "custom", "send", "--json-file"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := make(chan string, 3)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/cgi-bin/stable_token" {
					fmt.Fprint(w, `{"access_token":"test","expires_in":7200}`)
					return
				}
				if r.URL.Path != tc.path || r.Method != "POST" || r.URL.Query().Get("access_token") != "test" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL)
				}
				var v any
				if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
					t.Error(err)
				}
				b, _ := json.Marshal(v)
				requests <- string(b)
				fmt.Fprint(w, `{"errcode":0,"media_id":"draft"}`)
			}))
			defer srv.Close()
			home := t.TempDir()
			env := map[string]string{"WECHAT_MP_CLI_API_BASE": srv.URL}
			args := tc.args
			if tc.file != "" {
				args = append(args, writeFile(t, home, "request.json", tc.file))
			}
			if tc.write {
				if r := runCLI(home, env, append(args, "--dry-run")...); r.ExitCode != 5 {
					t.Fatal(r.Stdout)
				}
				args = append(args, "--dangerous")
				dry := decodeOK(t, runCLI(home, env, append(args, "--dry-run")...))
				if len(requests) != 0 {
					t.Fatal("write during preview")
				}
				args = append(args, "--confirm", dry["confirm_token"].(string))
			}
			decodeOK(t, runCLI(home, env, args...))
			var want any
			if err := json.Unmarshal([]byte(tc.body), &want); err != nil {
				t.Fatal(err)
			}
			b, _ := json.Marshal(want)
			if len(requests) != 1 {
				t.Fatalf("expected one request, got %d", len(requests))
			}
			if got := <-requests; got != string(b) {
				t.Errorf("got %s, want %s", got, b)
			}
		})
	}
}

func TestRefuseUnsafeOrInvalidRequests(t *testing.T) {
	home := t.TempDir()
	for _, tc := range []struct {
		args    []string
		payload string
	}{
		{[]string{"message", "custom", "send", "--json-file"}, `{"touser":"u","msgtype":"text","text":{"content":"ok","extra":[{"access_token":"DO_NOT_PRINT"}]}}`},
		{[]string{"message", "custom", "send", "--json-file"}, `{"touser":"u","msgtype":"text","appSecret":"DO_NOT_PRINT","text":{"content":"ok"}}`},
		{[]string{"message", "custom", "send", "--json-file"}, `{"touser":"u","msgtype":"text","text":{}}`},
		{[]string{"message", "subscription", "add", "--json-file"}, `{"tid":"1","kidList":[1,"two"],"sceneDesc":"test"}`},
		{[]string{"message", "subscription", "add", "--json-file"}, `{"tid":"1","kidList":[1],"sceneDesc":"test"}`},
		{[]string{"draft", "update", "--media-id", "D", "--article-file"}, `{"title":"P","article_type":"newspic","image_info":{"image_list":[{"image_media_id":"i"}]}}`},
	} {
		path := writeFile(t, home, "invalid.json", tc.payload)
		r := runCLI(home, nil, append(tc.args, path, "--dry-run", "--dangerous")...)
		if e := decodeEnvelope(t, r.Stdout); e.Error == nil || e.Error.Code != "E_VALIDATION" || strings.Contains(r.Stdout+r.Stderr, "DO_NOT_PRINT") {
			t.Errorf("unsafe or accepted input for %v", tc.args)
		}
	}
}

func TestInvalidOfficialRequests(t *testing.T) {
	home := t.TempDir()
	invalid := writeFile(t, home, "bad.json", `[{"title":"bad","content":"c","thumb_media_id":"i","cover_info":{"crop_percent_list":[{"ratio":"16_9","x1":"0","x2":"1","y1":"0","y2":"1"}]}}]`)
	for _, args := range [][]string{
		{"draft", "create", "--articles-file", invalid},
		{"draft", "create", "--articles-file", invalid, "--title", "conflict"},
		{"message", "mass", "speed-set", "--speed", "5"},
		{"message", "subscription", "titles", "--ids", "1", "--start", "0", "--limit", "31"},
		{"message", "custom", "send", "--json-file", invalid},
		{"user", "blacklist", "add", "--openid-list", "a,,b"},
	} {
		r := runCLI(home, nil, append(args, "--dangerous", "--dry-run")...)
		if e := decodeEnvelope(t, r.Stdout); e.Error == nil || e.Error.Code != "E_VALIDATION" {
			t.Fatalf("%v: %s", args, r.Stdout)
		}
	}
}
