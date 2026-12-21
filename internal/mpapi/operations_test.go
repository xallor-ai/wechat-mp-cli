package mpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOperationResponsePreservesIDs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("access_token") != "test" {
			t.Error("missing token")
		}
		if r.Method == "GET" && r.URL.Query().Get("kf_account") != "a+b@wx" {
			t.Error("invalid query")
		}
		_, _ = io.WriteString(w, `{"msgid":9007199254740993,"items":[{"kf_id":123}],"count":2,"tid":123,"valid":1,"tagid_list":[134,2]}`)
	}))
	defer srv.Close()
	for _, method := range []string{"GET", "POST"} {
		result, err := New(srv.URL).RunOperation(context.Background(), "test", Operation{Method: method, Path: "/test"}, map[string]any{"kf_account": "a+b@wx"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := json.Marshal(result)
		if err != nil || string(raw) != `{"count":2,"items":[{"kf_id":"123"}],"msgid":"9007199254740993","tagid_list":["134","2"],"tid":"123","valid":1}` {
			t.Fatalf("%s: %s %v", method, raw, err)
		}
	}
}

func TestInvalidOperation(t *testing.T) {
	for _, op := range []Operation{{Name: "customer avatar", Method: "POST"}, {Method: "PATCH"}} {
		if _, err := New("http://invalid.invalid").RunOperation(context.Background(), "t", op, nil, nil); err == nil {
			t.Fatal("expected validation error")
		}
	}
}
