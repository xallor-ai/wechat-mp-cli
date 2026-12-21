package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAnalyticsRequests(t *testing.T) {
	for _, tc := range []struct{ group, name, path string }{
		{"message", "daily", "getupstreammsg"}, {"message", "hour", "getupstreammsghour"}, {"message", "week", "getupstreammsgweek"}, {"message", "month", "getupstreammsgmonth"},
		{"message", "dist", "getupstreammsgdist"}, {"message", "dist-week", "getupstreammsgdistweek"}, {"message", "dist-month", "getupstreammsgdistmonth"},
		{"interface", "summary", "getinterfacesummary"}, {"interface", "summary-hour", "getinterfacesummaryhour"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			begin, end := "2025-01-01", "2025-01-01"
			if tc.name == "daily" {
				end = "2025-01-02"
			}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/cgi-bin/stable_token" {
					fmt.Fprint(w, `{"access_token":"test","expires_in":7200}`)
					return
				}
				var dates map[string]string
				if r.URL.Query().Get("access_token") != "test" || r.Method != "POST" || r.URL.Path != "/datacube/"+tc.path || json.NewDecoder(r.Body).Decode(&dates) != nil || dates["begin_date"] != begin || dates["end_date"] != end {
					t.Error("wrong analytics request", r.URL.Path, dates)
				}
				fmt.Fprint(w, `{"list":[{"count":7}]}`)
			}))
			defer srv.Close()
			data := decodeOK(t, runCLI(t.TempDir(), map[string]string{"WECHAT_MP_CLI_API_BASE": srv.URL}, "analytics", tc.group, tc.name, "--begin-date", begin, "--end-date", end))
			if fmt.Sprint(data["_untrusted"]) != "[list]" || len(data["list"].([]any)) != 1 || data["begin_date"] != begin || data["end_date"] != end {
				t.Fatal(data)
			}
		})
	}
	r := runCLI(t.TempDir(), nil, "analytics", "message", "daily", "--begin-date", "2025-02-02", "--end-date", "2025-01-02")
	if e := decodeEnvelope(t, r.Stdout); e.Error == nil || e.Error.Code != "E_VALIDATION" {
		t.Fatal("expected date validation")
	}
}
