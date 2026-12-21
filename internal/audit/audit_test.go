package audit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSanitizeArgsRedactsURLCredentials(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{
			name: "url flag with user and password",
			in:   []string{"setup", "proxy", "set", "--url", "http://user:pass@proxy.example.com:8080", "--dry-run"},
			want: []string{"setup", "proxy", "set", "--url", "http://***:***@proxy.example.com:8080", "--dry-run"},
		},
		{
			name: "url equals form",
			in:   []string{"setup", "proxy", "set", "--url=https://alice:s3cret@proxy.example.com:8443"},
			want: []string{"setup", "proxy", "set", "--url=https://***:***@proxy.example.com:8443"},
		},
		{
			name: "standalone https url",
			in:   []string{"draft", "create", "https://writer:pw@cdn.example.com/upload"},
			want: []string{"draft", "create", "https://***:***@cdn.example.com/upload"},
		},
		{
			name: "socks5 user and password",
			in:   []string{"--url", "socks5://proxyuser:proxypass@127.0.0.1:1080"},
			want: []string{"--url", "socks5://***:***@127.0.0.1:1080"},
		},
		{
			name: "socks5h user only",
			in:   []string{"--url=socks5h://proxyuser@proxy.example.com:1080"},
			want: []string{"--url=socks5h://***@proxy.example.com:1080"},
		},
		{
			name: "user only with separate flag",
			in:   []string{"--url", "http://onlyuser@proxy.example.com"},
			want: []string{"--url", "http://***@proxy.example.com"},
		},
		{
			name: "raw at sign in password",
			in:   []string{"--url", "http://user:p@ss@proxy.example.com:8080"},
			want: []string{"--url", "http://***:***@proxy.example.com:8080"},
		},
		{
			name: "raw special characters in password",
			in:   []string{"--url", "https://user:p@ss!$&'()*+,;=@proxy.example.com/path"},
			want: []string{"--url", "https://***:***@proxy.example.com/path"},
		},
		{
			name: "percent-encoded credentials",
			in:   []string{"--url", "http://us%65r:p%40ss%3Aword@proxy.example.com:8080"},
			want: []string{"--url", "http://***:***@proxy.example.com:8080"},
		},
		{
			name: "url without credentials unchanged",
			in:   []string{"--url", "http://proxy.example.com:8080"},
			want: []string{"--url", "http://proxy.example.com:8080"},
		},
		{
			name: "path at-sign is not userinfo",
			in:   []string{"--source-url", "https://example.com/path/@user"},
			want: []string{"--source-url", "https://example.com/path/@user"},
		},
		{
			name: "query at-sign is not userinfo",
			in:   []string{"https://example.com/search?q=@user"},
			want: []string{"https://example.com/search?q=@user"},
		},
		{
			name: "ipv6 host with credentials",
			in:   []string{"--url", "socks5://user:pass@[2001:db8::1]:1080"},
			want: []string{"--url", "socks5://***:***@[2001:db8::1]:1080"},
		},
		{
			name: "uppercase scheme preserved",
			in:   []string{"--url", "HTTP://User:Pass@Proxy.Example.COM:8080"},
			want: []string{"--url", "HTTP://***:***@Proxy.Example.COM:8080"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitizeArgs(tt.in)
			if strings.Join(got, "\x00") != strings.Join(tt.want, "\x00") {
				t.Fatalf("sanitizeArgs(%q) = %q, want %q", tt.in, got, tt.want)
			}
			joined := strings.Join(got, " ")
			for _, leak := range []string{"user:pass", "alice:s3cret", "writer:pw", "proxyuser:proxypass", "p@ss", "p%40ss", "onlyuser@", "proxyuser@"} {
				if strings.Contains(joined, leak) {
					t.Fatalf("sanitized args still contain credential fragment %q: %q", leak, got)
				}
			}
		})
	}
}

func TestSanitizeArgsKeepsExistingSensitiveFlagRedaction(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{
			name: "secret separate value omitted",
			in:   []string{"setup", "account", "add", "--secret", "s3cret-value", "--alias", "prod"},
			want: []string{"setup", "account", "add", "--alias", "prod"},
		},
		{
			name: "secret equals form",
			in:   []string{"setup", "account", "add", "--secret=s3cret-value"},
			want: []string{"setup", "account", "add", "--secret=***"},
		},
		{
			name: "token separate value omitted",
			in:   []string{"webhook", "verify", "--token", "webhook-token", "--nonce", "n1"},
			want: []string{"webhook", "verify", "--nonce", "n1"},
		},
		{
			name: "token equals form",
			in:   []string{"--token=webhook-token"},
			want: []string{"--token=***"},
		},
		{
			name: "confirm separate value omitted",
			in:   []string{"setup", "proxy", "set", "--confirm", "ct_example_token", "--dry-run"},
			want: []string{"setup", "proxy", "set", "--dry-run"},
		},
		{
			name: "confirm equals form",
			in:   []string{"--confirm=ct_example_token"},
			want: []string{"--confirm=***"},
		},
		{
			name: "secret-env name is not a secret",
			in:   []string{"--secret-env", "WECHAT_MP_CLI_APP_SECRET"},
			want: []string{"--secret-env", "WECHAT_MP_CLI_APP_SECRET"},
		},
		{
			name: "token-env name is not a secret",
			in:   []string{"--token-env", "WECHAT_MP_CLI_WEBHOOK_TOKEN"},
			want: []string{"--token-env", "WECHAT_MP_CLI_WEBHOOK_TOKEN"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitizeArgs(tt.in)
			if strings.Join(got, "\x00") != strings.Join(tt.want, "\x00") {
				t.Fatalf("sanitizeArgs(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestLogWritesRedactedURLCredentials(t *testing.T) {
	dir := t.TempDir()
	testDir = dir
	t.Cleanup(func() { testDir = "" })
	t.Setenv("WECHAT_MP_CLI_NO_AUDIT", "")

	args := []string{
		"setup", "proxy", "set",
		"--url", "http://audituser:auditpass@proxy.example.com:8080",
		"--confirm", "ct_should_not_appear",
		"--dry-run",
	}
	Log("wechat-mp-cli setup proxy set", args, 0, 12)

	files, err := Files()
	if err != nil {
		t.Fatalf("Files() error = %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("Files() = %v, want one audit file", files)
	}

	raw, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	line := strings.TrimSpace(string(raw))
	if strings.Contains(line, "audituser") || strings.Contains(line, "auditpass") || strings.Contains(line, "ct_should_not_appear") {
		t.Fatalf("audit log leaked credentials: %s", line)
	}

	var got entry
	if err := json.Unmarshal([]byte(line), &got); err != nil {
		t.Fatalf("audit line is not JSON: %v (%s)", err, line)
	}
	wantArgs := []string{
		"setup", "proxy", "set",
		"--url", "http://***:***@proxy.example.com:8080",
		"--dry-run",
	}
	if strings.Join(got.Args, "\x00") != strings.Join(wantArgs, "\x00") {
		t.Fatalf("logged args = %q, want %q", got.Args, wantArgs)
	}
	if got.Cmd != "wechat-mp-cli setup proxy set" {
		t.Fatalf("logged cmd = %q", got.Cmd)
	}
	if got.Exit != 0 || got.Ms != 12 {
		t.Fatalf("logged exit/ms = %d/%d", got.Exit, got.Ms)
	}
}

func TestLogRedactsEqualsFormAndUserOnlyURL(t *testing.T) {
	dir := t.TempDir()
	testDir = dir
	t.Cleanup(func() { testDir = "" })
	t.Setenv("WECHAT_MP_CLI_NO_AUDIT", "")

	Log("wechat-mp-cli setup proxy set", []string{
		"setup", "proxy", "set",
		"--url=socks5h://onlyuser@proxy.example.com:1080",
	}, 0, 3)

	files, err := Files()
	if err != nil {
		t.Fatalf("Files() error = %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("Files() = %v, want one audit file", files)
	}
	raw, err := os.ReadFile(filepath.Clean(files[0]))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	line := string(raw)
	if strings.Contains(line, "onlyuser") {
		t.Fatalf("audit log leaked username: %s", line)
	}
	if !strings.Contains(line, "socks5h://***@proxy.example.com:1080") {
		t.Fatalf("audit log missing redacted URL: %s", line)
	}
}

func TestLogNoAuditEnvSkipsWrite(t *testing.T) {
	dir := t.TempDir()
	testDir = dir
	t.Cleanup(func() { testDir = "" })
	t.Setenv("WECHAT_MP_CLI_NO_AUDIT", "1")

	Log("wechat-mp-cli setup proxy set", []string{"--url", "http://user:pass@proxy.example.com:8080"}, 0, 1)

	files, err := Files()
	if err != nil {
		t.Fatalf("Files() error = %v", err)
	}
	if len(files) != 0 {
		t.Fatalf("Files() = %v, want no files when audit is disabled", files)
	}
}
