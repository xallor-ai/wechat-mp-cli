package audit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/fatecannotbealtered/wechat-mp-cli/internal/config"
)

var (
	auditJSONMarshal = json.Marshal
	auditReadDir     = os.ReadDir
)

// entry is a single audit log record written as one JSON line.
type entry struct {
	Ts   string   `json:"ts"`
	Cmd  string   `json:"cmd"`
	Args []string `json:"args"`
	Exit int      `json:"exit"`
	Ms   int64    `json:"ms"`
}

// Dir returns the audit log directory ~/.wechat-mp-cli/audit/
func Dir() string {
	if testDir != "" {
		return testDir
	}
	return filepath.Join(config.Dir(), "audit")
}

// testDir overrides Dir() when set (for testing).
var testDir string

// Log writes one audit entry to the current month's JSONL file.
// It is a no-op if WECHAT_MP_CLI_NO_AUDIT=1. It performs lazy cleanup of old files.
func Log(cmdPath string, args []string, exitCode int, durationMs int64) {
	if os.Getenv("WECHAT_MP_CLI_NO_AUDIT") == "1" {
		return
	}

	dir := Dir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return // silently skip if we can't create the directory
	}

	// Lazy cleanup of old files
	cleanup(dir)

	e := entry{
		Ts:   time.Now().UTC().Format(time.RFC3339Nano),
		Cmd:  cmdPath,
		Args: sanitizeArgs(args),
		Exit: exitCode,
		Ms:   durationMs,
	}
	data, err := auditJSONMarshal(e)
	if err != nil {
		return
	}
	data = append(data, '\n')

	filename := "audit-" + time.Now().UTC().Format("2006-01") + ".jsonl"
	path := filepath.Join(dir, filename)

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()

	_, _ = f.Write(data)
}

// retentionMonths returns the number of months to keep audit files.
// Defaults to 3. Set WECHAT_MP_CLI_AUDIT_RETENTION_MONTHS=0 to disable cleanup.
func retentionMonths() int {
	s := os.Getenv("WECHAT_MP_CLI_AUDIT_RETENTION_MONTHS")
	if s == "" {
		return 3
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return 3
	}
	return n
}

// cleanup removes audit JSONL files older than the retention period.
func cleanup(dir string) {
	months := retentionMonths()
	if months == 0 {
		return
	}

	cutoff := time.Now().AddDate(0, -months, 0).Format("2006-01")

	entries, err := auditReadDir(dir)
	if err != nil {
		return
	}

	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, "audit-") || !strings.HasSuffix(name, ".jsonl") {
			continue
		}
		// Extract YYYY-MM from "audit-YYYY-MM.jsonl"
		ym := strings.TrimPrefix(name, "audit-")
		ym = strings.TrimSuffix(ym, ".jsonl")
		if ym < cutoff {
			_ = os.Remove(filepath.Join(dir, name))
		}
	}
}

// sensitiveFlags contains flag names that should have their values redacted.
var sensitiveFlags = map[string]bool{
	"long-data": true, "openid": true, "openid-list": true, "remark": true, "touser": true, "invite-wx": true, "kf-account": true, "nickname": true,
	"secret":  true,
	"token":   true,
	"confirm": true,
}

// sanitizeArgs removes sensitive flag values and redacts URL credentials.
// Handles: --token value, --token=value, -t value, -t=value, and URL userinfo
// in any remaining argument (--url value, --url=value, or a standalone URL).
func sanitizeArgs(args []string) []string {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		lower := strings.ToLower(arg)

		// Check for combined flag+value (e.g., -t=xxx or --token=xxx)
		if strings.Contains(lower, "=") {
			flag := strings.TrimPrefix(strings.TrimPrefix(strings.SplitN(lower, "=", 2)[0], "--"), "-")
			if sensitiveFlags[flag] {
				// Replace with redacted version
				parts := strings.SplitN(arg, "=", 2)
				out = append(out, parts[0]+"=***")
				continue
			}
		}

		// Check if this is a sensitive flag followed by a value
		stripped := strings.TrimPrefix(lower, "--")
		stripped = strings.TrimPrefix(stripped, "-")

		if sensitiveFlags[stripped] {
			i++ // skip next arg (the value)
			continue
		}

		out = append(out, redactURLCredentials(arg))
	}
	return out
}

// redactURLCredentials replaces URL userinfo in arg with *** (user-only) or
// ***:*** (user and password) so credentials embedded in audited arguments
// are not written in plaintext. Paths and queries that merely contain '@'
// are left unchanged.
func redactURLCredentials(arg string) string {
	if !strings.Contains(arg, "://") || !strings.Contains(arg, "@") {
		return arg
	}

	var b strings.Builder
	b.Grow(len(arg))
	changed := false
	i := 0
	for i < len(arg) {
		sep := findSchemeSep(arg, i)
		if sep < 0 {
			b.WriteString(arg[i:])
			break
		}
		schemeEnd := sep + 3
		b.WriteString(arg[i:schemeEnd])

		authEnd := authorityEnd(arg, schemeEnd)
		authority := arg[schemeEnd:authEnd]
		if at := strings.LastIndex(authority, "@"); at > 0 {
			userinfo := authority[:at]
			if strings.Contains(userinfo, ":") {
				b.WriteString("***:***")
			} else {
				b.WriteString("***")
			}
			b.WriteByte('@')
			b.WriteString(authority[at+1:])
			changed = true
		} else {
			b.WriteString(authority)
		}
		i = authEnd
	}
	if !changed {
		return arg
	}
	return b.String()
}

func authorityEnd(s string, start int) int {
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '/', '?', '#', ' ', '\t':
			return i
		}
	}
	return len(s)
}

func findSchemeSep(s string, from int) int {
	for i := from; i+2 < len(s); i++ {
		if s[i] != ':' || s[i+1] != '/' || s[i+2] != '/' {
			continue
		}
		j := i - 1
		if j < from || !isSchemeTail(s[j]) {
			continue
		}
		for j >= from && isSchemeTail(s[j]) {
			j--
		}
		start := j + 1
		if start < i && isSchemeStart(s[start]) {
			return i
		}
	}
	return -1
}

func isSchemeStart(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
}

func isSchemeTail(c byte) bool {
	return isSchemeStart(c) || (c >= '0' && c <= '9') || c == '+' || c == '-' || c == '.'
}

// Files returns the list of audit JSONL files in the audit directory, sorted by name.
// Exported for testing.
func Files() ([]string, error) {
	dir := Dir()
	entries, err := auditReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".jsonl") {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(files)
	return files, nil
}
