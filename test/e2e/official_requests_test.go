package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

type officialRequest struct {
	name, path, body, file string
	args                   []string
	write                  bool
}

func checkOfficialRequests(t *testing.T, cases []officialRequest) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var refresh atomic.Int32
			requests := make(chan string, 3)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/cgi-bin/stable_token" {
					refresh.Add(1)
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
				if len(requests) != 0 || refresh.Load() != 0 {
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

func TestOfficialRequestHarness(t *testing.T) {
	checkOfficialRequests(t, []officialRequest{{"draft", "/cgi-bin/draft/get", `{"media_id":"D"}`, "", []string{"draft", "get", "--media-id", "D"}, false}})
}
