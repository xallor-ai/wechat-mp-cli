package e2e

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/fatecannotbealtered/wechat-mp-cli/internal/mpapi"
)

func TestNewspicValidation(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"no title", []string{"--image-media-id", "m1"}},
		{"no images", []string{"--title", "Pic"}},
		{"both sources", []string{"--title", "Pic", "--image-media-id", "m1", "--content", "hi", "--content-file", writeFile(t, dir, "body", "hi")}},
		{"missing second image", []string{"--title", "Pic", "--image", writePNG(t, dir), "--image", filepath.Join(dir, "missing.png")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"draft", "newspic", "--dangerous", "--dry-run"}, tc.args...)
			r := runCLI(dir, nil, args...)
			env := decodeEnvelope(t, r.Stdout)
			if r.ExitCode != 2 || env.Error == nil || env.Error.Code != "E_VALIDATION" || env.Error.Retryable {
				t.Fatalf("expected non-retryable validation error: %s", r.Stdout)
			}
		})
	}
	r := runCLI(dir, nil, "draft", "newspic", "--title", "Pic", "--image-media-id", "m1", "--dry-run")
	if r.ExitCode != 5 {
		t.Fatalf("expected --dangerous gate: %s", r.Stdout)
	}
}

func TestNewspicConfirm(t *testing.T) {
	var calls atomic.Int32
	mock := universalMux()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path == "/cgi-bin/draft/add" {
			var draft mpapi.DraftAddRequest
			if err := json.NewDecoder(r.Body).Decode(&draft); err != nil || len(draft.Articles) != 1 || draft.Articles[0].ImageInfo == nil {
				t.Errorf("unexpected draft: %+v, %v", draft, err)
			} else if list := draft.Articles[0].ImageInfo.ImageList; len(list) != 3 || list[0].ImageMediaID != "MEDIA_ID" || list[1].ImageMediaID != "MEDIA_ID" || list[2].ImageMediaID != "m1" {
				t.Errorf("unexpected image order: %+v", list)
			}
		}
		mock.ServeHTTP(w, r)
	}))
	defer server.Close()

	dir := t.TempDir()
	img := writePNG(t, dir)
	raw, err := os.ReadFile(img)
	if err != nil {
		t.Fatal(err)
	}
	second := writeFile(t, dir, "second.png", string(raw))
	body := writeFile(t, dir, "body.txt", "hello")
	args := []string{"draft", "newspic", "--dangerous", "--title", "Pic", "--content-file", body, "--image", img, "--image", second, "--image-media-id", "m1"}
	env := map[string]string{"WECHAT_MP_CLI_API_BASE": server.URL, "WECHAT_MP_CLI_ACCOUNT": "test"}
	dry := decodeOK(t, runCLI(dir, env, append(args, "--dry-run")...))
	preview := dry["preview"].(map[string]any)
	if dry["operation"] != "draft.newspic" || preview["image_count"] != float64(3) || preview["content_size"] != float64(5) || preview["article_type"] != "newspic" {
		t.Fatalf("unexpected preview: %v", preview)
	}
	args = append(args, "--confirm", dry["confirm_token"].(string))
	reject := func(t *testing.T, code int) {
		t.Helper()
		r := runCLI(dir, env, args...)
		if r.ExitCode != code || calls.Load() != 0 {
			t.Fatalf("expected exit %d before any API calls, got %d with %d calls: %s", code, r.ExitCode, calls.Load(), r.Stdout)
		}
	}
	t.Run("same alias different account", func(t *testing.T) {
		env["WECHAT_MP_CLI_APP_ID"] = "wx-other"
		defer delete(env, "WECHAT_MP_CLI_APP_ID")
		reject(t, 5)
	})
	t.Run("replaced image", func(t *testing.T) {
		writeFile(t, dir, "second.png", string(raw)+"changed")
		reject(t, 5)
	})
	t.Run("deleted image", func(t *testing.T) {
		if err := os.Remove(second); err != nil {
			t.Fatal(err)
		}
		reject(t, 2)
	})
	writeFile(t, dir, "second.png", string(raw))
	got := decodeOK(t, runCLI(dir, env, args...))
	if got["media_id"] != "MEDIA_ID" || got["account"] != "test" || calls.Load() != 4 {
		t.Fatalf("unexpected draft or call count: %v, calls=%d", got, calls.Load())
	}
}
