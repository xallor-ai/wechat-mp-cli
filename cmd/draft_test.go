package cmd

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestResolveDraftUsesFrontmatterAndFirstImageCover(t *testing.T) {
	resetDraftCreate := draftCreate
	defer func() { draftCreate = resetDraftCreate }()

	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "imgs"), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	mdPath := filepath.Join(dir, "article.md")
	if err := os.WriteFile(mdPath, []byte(`---
title: FM Title
author: Alice
summary: FM summary
sourceUrl: https://example.com/source
need_open_comment: 1
---

# Ignored Heading

Body text.

![cover](imgs/cover.png)
`), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	draftCreate = struct {
		account            string
		title              string
		author             string
		digest             string
		content            string
		contentFile        string
		markdownFile       string
		htmlFile           string
		coverMediaID       string
		coverFile          string
		sourceURL          string
		needOpenComment    int
		onlyFansCanComment int
		uploadImages       bool
	}{markdownFile: mdPath, needOpenComment: -1, onlyFansCanComment: -1, uploadImages: true}

	resolved, err := resolveDraft(draftCreate)
	if err != nil {
		t.Fatalf("resolveDraft() error = %v", err)
	}
	if resolved.Title != "FM Title" || resolved.Author != "Alice" || resolved.Digest != "FM summary" {
		t.Fatalf("resolved metadata = %#v", resolved)
	}
	if resolved.SourceURL != "https://example.com/source" {
		t.Fatalf("SourceURL = %q", resolved.SourceURL)
	}
	if resolved.CoverSource != "first_local_inline_image" {
		t.Fatalf("CoverSource = %q", resolved.CoverSource)
	}
	if filepath.Base(resolved.CoverFile) != "cover.png" {
		t.Fatalf("CoverFile = %q", resolved.CoverFile)
	}
	if resolved.NeedOpenComment == nil || *resolved.NeedOpenComment != 1 {
		t.Fatalf("NeedOpenComment = %#v", resolved.NeedOpenComment)
	}
}

func TestDraftNewspicValidationAndDryRun(t *testing.T) {
	t.Run("missing title", func(t *testing.T) {
		env, exit := runDraftNewspic(t, "--image-media-id", "MEDIA", "--dangerous", "--dry-run")
		if exit != 2 {
			t.Fatalf("exit = %d, want 2; envelope = %v", exit, env)
		}
		if code, _ := envError(t, env)["code"].(string); code != "E_VALIDATION" {
			t.Fatalf("error = %v", env["error"])
		}
	})

	t.Run("missing images", func(t *testing.T) {
		env, exit := runDraftNewspic(t, "--title", "Hello", "--content", "<p>hi</p>", "--dangerous", "--dry-run")
		if exit != 2 {
			t.Fatalf("exit = %d, want 2; envelope = %v", exit, env)
		}
		errObj := envError(t, env)
		if errObj["code"] != "E_VALIDATION" {
			t.Fatalf("error = %v", errObj)
		}
		msg, _ := errObj["message"].(string)
		if msg != "at least one --image or --image-media-id is required" {
			t.Fatalf("message = %q", msg)
		}
	})

	t.Run("both content sources", func(t *testing.T) {
		env, exit := runDraftNewspic(t, "--title", "Hello", "--content", "<p>hi</p>", "--content-file", "body.html", "--image-media-id", "MEDIA", "--dangerous", "--dry-run")
		if exit != 2 {
			t.Fatalf("exit = %d, want 2; envelope = %v", exit, env)
		}
		errObj := envError(t, env)
		if errObj["code"] != "E_VALIDATION" || errObj["message"] != "use only one of --content or --content-file" {
			t.Fatalf("error = %v", errObj)
		}
	})

	t.Run("requires dangerous", func(t *testing.T) {
		env, exit := runDraftNewspic(t, "--title", "Hello", "--image-media-id", "MEDIA", "--dry-run")
		if exit != 5 {
			t.Fatalf("exit = %d, want 5; envelope = %v", exit, env)
		}
		if code, _ := envError(t, env)["code"].(string); code != "E_CONFIRMATION_REQUIRED" {
			t.Fatalf("error = %v", env["error"])
		}
	})

	t.Run("dry-run", func(t *testing.T) {
		dir := t.TempDir()
		body := "<p>pic</p>"
		contentPath := filepath.Join(dir, "body.html")
		if err := os.WriteFile(contentPath, []byte(body), 0o600); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}
		env, exit := runDraftNewspic(t,
			"draft", "newspic",
			"--title", "Hello",
			"--author", "Ada",
			"--content-file", contentPath,
			"--image-media-id", "m1",
			"--image-media-id", "m2",
			"--dry-run",
			"--dangerous",
		)
		if exit != 0 {
			t.Fatalf("exit = %d, envelope = %v", exit, env)
		}
		if ok, _ := env["ok"].(bool); !ok {
			t.Fatalf("ok = false, envelope = %v", env)
		}
		data := envData(t, env)
		if data["operation"] != "draft.newspic" {
			t.Fatalf("operation = %#v", data["operation"])
		}
		token, _ := data["confirm_token"].(string)
		if token == "" {
			t.Fatalf("confirm_token missing: %v", data)
		}
		preview, _ := data["preview"].(map[string]any)
		if preview["article_type"] != "newspic" || preview["api_operation"] != "draft/add" || preview["will_call_api"] != true {
			t.Fatalf("preview = %#v", preview)
		}
		if preview["content_size"].(float64) != float64(len(body)) {
			t.Fatalf("content_size = %#v", preview["content_size"])
		}
		if preview["image_count"].(float64) != 2 {
			t.Fatalf("image_count = %#v", preview["image_count"])
		}
	})
}

// runDraftNewspic executes `draft newspic` through rootCmd and returns the JSON envelope.
// args may omit the command words; a leading "draft" is kept so callers can pass the full path.
func runDraftNewspic(t *testing.T, args ...string) (map[string]any, int) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("WECHAT_MP_CLI_NO_AUDIT", "1")

	prev := draftNewspic
	prevDry, prevConfirm, prevForce := dryRun, confirmFlag, forceMode
	prevDangerous, prevCompact, prevQuiet := dangerousMode, compactJSON, quietMode
	prevFormat, prevJSONAlias, prevJSONMode := formatMode, jsonAlias, jsonMode
	t.Cleanup(func() {
		draftNewspic = prev
		dryRun, confirmFlag, forceMode = prevDry, prevConfirm, prevForce
		dangerousMode, compactJSON, quietMode = prevDangerous, prevCompact, prevQuiet
		formatMode, jsonAlias, jsonMode = prevFormat, prevJSONAlias, prevJSONMode
		rootCmd.SetArgs(nil)
	})
	draftNewspic = newspicOptions{needOpenComment: -1, onlyFansCanComment: -1}
	dryRun, confirmFlag, forceMode = false, "", false
	dangerousMode, compactJSON, quietMode = false, false, false
	formatMode, jsonAlias, jsonMode = formatJSON, false, true

	if len(args) == 0 || args[0] != "draft" {
		args = append([]string{"draft", "newspic"}, args...)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	origStdout := os.Stdout
	os.Stdout = w
	rootCmd.SetArgs(args)
	execErr := ExecuteContext(context.Background())
	_ = w.Close()
	os.Stdout = origStdout
	out, _ := io.ReadAll(r)
	_ = r.Close()
	_ = execErr

	var env map[string]any
	if err := json.Unmarshal(out, &env); err != nil {
		t.Fatalf("output is not a single JSON envelope (%v): %s", err, out)
	}
	return env, LastExitCode()
}
