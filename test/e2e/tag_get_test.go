package e2e

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTagGetWireContract(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/cgi-bin/stable_token" {
			fmt.Fprint(w, `{"access_token":"tag-test","expires_in":7200}`)
			return
		}
		b, err := io.ReadAll(r.Body)
		if r.Method != "GET" || r.URL.Path != "/cgi-bin/tags/get" || r.URL.Query().Get("access_token") != "tag-test" || len(b) != 0 || err != nil {
			t.Errorf("unexpected tag request: method=%s path=%s body=%q", r.Method, r.URL.Path, b)
		}
		fmt.Fprint(w, `{"tags":[{"id":7,"name":"example","count":3}]}`)
	}))
	defer srv.Close()
	data := decodeOK(t, runCLI(t.TempDir(), map[string]string{"WECHAT_MP_CLI_API_BASE": srv.URL}, "tag", "get"))
	if fmt.Sprint(data["_untrusted"]) != "[tags]" || len(data["tags"].([]any)) != 1 {
		t.Fatal(data)
	}
}
