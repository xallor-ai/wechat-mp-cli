package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMenuRequests(t *testing.T) {
	checkOfficialRequests(t, []officialRequest{
		{"match", "/cgi-bin/menu/trymatch", `{"user_id":"OPENID"}`, "", []string{"menu", "trymatch", "--user-id", "OPENID"}, false},
	})
}

func TestMenuReadAndDelete(t *testing.T) {
	calls := make(chan string, 5)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/cgi-bin/stable_token" {
			fmt.Fprint(w, `{"access_token":"t","expires_in":7200}`)
			return
		}
		if r.URL.Query().Get("access_token") != "t" {
			t.Error("missing token")
		}
		if r.Method == "POST" {
			var obj map[string]string
			if json.NewDecoder(r.Body).Decode(&obj) != nil || obj["menuid"] != "100" {
				t.Error("wrong menu body")
			}
		}
		calls <- r.Method + " " + r.URL.Path
		fmt.Fprint(w, `{"errcode":0}`)
	}))
	defer srv.Close()
	home := t.TempDir()
	env := map[string]string{"WECHAT_MP_CLI_API_BASE": srv.URL}
	decodeOK(t, runCLI(home, env, "menu", "legacy-get"))
	if len(calls) != 1 || <-calls != "GET /cgi-bin/menu/get" {
		t.Fatal("legacy-get route")
	}
	dry := decodeOK(t, runCLI(home, env, "menu", "delconditional", "--menuid", "100", "--dangerous", "--dry-run"))
	apply := func(id string) cmdResult {
		return runCLI(home, env, "menu", "delconditional", "--menuid", id, "--dangerous", "--confirm", dry["confirm_token"].(string))
	}
	if apply("101").ExitCode != 5 || len(calls) != 0 {
		t.Fatal("unexpected deletion")
	}
	decodeOK(t, apply("100"))
	if len(calls) != 1 || <-calls != "POST /cgi-bin/menu/delconditional" {
		t.Fatal("wrong delete route")
	}
}
