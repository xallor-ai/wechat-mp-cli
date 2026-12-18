package cmd

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/fatecannotbealtered/wechat-mp-cli/internal/images"
	"github.com/fatecannotbealtered/wechat-mp-cli/internal/output"
)

func TestHandleError_GIFConstraintIsValidation(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("Pipe() error = %v", err)
	}
	origStdout := os.Stdout
	origJSON := jsonMode
	origExit := lastExit
	os.Stdout = w
	jsonMode = true
	lastExit = 0
	t.Cleanup(func() {
		os.Stdout = origStdout
		jsonMode = origJSON
		lastExit = origExit
	})

	got := handleError(&images.ConstraintError{
		Message: "GIF is over the WeChat GIF limit for body upload; not converted to JPEG",
		Details: map[string]any{"format": "gif", "reason": "gif_exceeds_size_limit"},
	})
	if closeErr := w.Close(); closeErr != nil {
		t.Fatalf("Close() error = %v", closeErr)
	}
	os.Stdout = origStdout
	if !errors.Is(got, ErrSilent) {
		t.Fatalf("handleError() = %v", got)
	}
	if lastExit != ExitBadArgs {
		t.Fatalf("exit = %d, want %d", lastExit, ExitBadArgs)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}
	var env map[string]any
	if err := json.Unmarshal(out, &env); err != nil {
		t.Fatalf("output is not JSON (%v): %s", err, out)
	}
	if env["ok"] != false {
		t.Fatalf("ok = %v", env["ok"])
	}
	errObj, _ := env["error"].(map[string]any)
	if errObj["code"] != output.ErrValidation {
		t.Fatalf("code = %v", errObj["code"])
	}
	if errObj["retryable"] != false {
		t.Fatalf("retryable = %v", errObj["retryable"])
	}
	details, _ := errObj["details"].(map[string]any)
	if details["reason"] != "gif_exceeds_size_limit" || details["format"] != "gif" {
		t.Fatalf("details = %v", details)
	}
}
