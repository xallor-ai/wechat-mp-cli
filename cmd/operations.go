package cmd

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/fatecannotbealtered/wechat-mp-cli/internal/mpapi"
	"github.com/spf13/cobra"
)

// Fields prefixed with @ describe a structured request file. A trailing ?
// denotes an optional flag. Scalar requests expose each field separately.
// Feature commands own their validation. Only transport and confirmation
// policy are shared. Hooks run before any external request.
var operationChecks = map[string]func(map[string]any) error{}

func init() {
	parents := map[string]*cobra.Command{"": rootCmd, "draft": draftCmd, "menu": menuCmd, "user": userCmd, "message": messageCmd, "message mass": messageMassCmd}
	for _, op := range mpapi.Operations {
		commandOutputSchemas[op.Name] = "wechat_result"
		parts := strings.Fields(op.Name)
		for i := 1; i < len(parts); i++ {
			path := strings.Join(parts[:i], " ")
			if parents[path] == nil {
				group := &cobra.Command{Use: parts[i-1], Short: "Manage WeChat " + path}
				parents[strings.Join(parts[:i-1], " ")].AddCommand(group)
				parents[path] = group
			}
		}
		parent := parents[strings.Join(parts[:len(parts)-1], " ")]
		leaf := &cobra.Command{Use: parts[len(parts)-1], Short: op.Summary, Args: cobra.NoArgs}
		if op.Write {
			writeCommand(leaf, "high", op.Summary+" for the selected account.")
		} else {
			readCommand(leaf, "wechat_result")
		}
		leaf.Flags().String("account", "", "Configured account alias")
		if strings.HasPrefix(op.Fields, "@") {
			leaf.Flags().String("json-file", "", "WeChat request JSON; required keys: "+op.Fields[1:])
		} else {
			for _, key := range strings.Fields(op.Fields) {
				if key == "appid:auto" {
					continue
				}
				field := strings.TrimSuffix(key, "?")
				name := fieldFlag(field)
				switch field {
				case "speed", "card_type", "start", "limit", "expire_seconds":
					leaf.Flags().Int(name, 0, "Integer "+field+" (required)")
				default:
					leaf.Flags().String(name, "", "WeChat "+key+" (comma-separated for openid_list)")
				}
			}
		}
		leaf.RunE = func(cmd *cobra.Command, args []string) error { return runOperation(cmd, op) }
		parent.AddCommand(leaf)
	}
}

func fieldFlag(field string) string {
	if field == "priTmplId" {
		return "template-id"
	}
	return strings.ReplaceAll(field, "_", "-")
}

func operationParams(cmd *cobra.Command, op mpapi.Operation) (map[string]any, error) {
	flags := cmd.Flags()
	params := map[string]any{}
	if op.Fields == "appid:auto" {
		return params, nil
	}
	if strings.HasPrefix(op.Fields, "@") {
		path, _ := flags.GetString("json-file")
		if path == "" {
			return nil, fmt.Errorf("--json-file is required")
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if !json.Valid(raw) {
			return nil, fmt.Errorf("invalid request JSON")
		}
		dec := json.NewDecoder(strings.NewReader(string(raw)))
		dec.UseNumber()
		if dec.Decode(&params) != nil || params == nil {
			return nil, fmt.Errorf("expected a JSON object")
		}
		if containsCredential(params) {
			return nil, fmt.Errorf("credentials are not allowed in request files")
		}
		for _, key := range strings.Fields(op.Fields[1:]) {
			optional := strings.HasSuffix(key, "?")
			key = strings.TrimSuffix(key, "?")
			value, ok := params[key]
			if !ok && optional {
				continue
			}
			if !ok || value == nil {
				return nil, fmt.Errorf("%s is required", key)
			}
			switch key {
			case "data":
				if obj, ok := value.(map[string]any); !ok || len(obj) == 0 {
					return nil, fmt.Errorf("data must be a nonempty object")
				}
			case "kidList", "keyword_name_list":
				list, ok := value.([]any)
				if !ok || len(list) == 0 {
					return nil, fmt.Errorf("%s must be a nonempty list", key)
				}
				if key == "kidList" && (len(list) < 2 || len(list) > 5) {
					return nil, fmt.Errorf("kidList needs 2-5 numeric IDs")
				}
				for _, item := range list {
					if key == "kidList" {
						number, ok := item.(json.Number)
						if _, err := number.Int64(); !ok || err != nil {
							return nil, fmt.Errorf("invalid keyword ID")
						}
					} else if s, ok := item.(string); !ok || strings.TrimSpace(s) == "" {
						return nil, fmt.Errorf("invalid keyword")
					}
				}
			default:
				if str, ok := value.(string); !ok || strings.TrimSpace(str) == "" {
					return nil, fmt.Errorf("%s must be a nonempty string", key)
				}
			}
		}
		return params, nil
	}
	for _, key := range strings.Fields(op.Fields) {
		field := strings.TrimSuffix(key, "?")
		flag := fieldFlag(field)
		if !flags.Changed(flag) {
			if key != field {
				continue
			}
			return nil, fmt.Errorf("--%s is required", flag)
		}
		if flags.Lookup(flag).Value.Type() == "int" {
			n, _ := flags.GetInt(flag)
			if n < 0 || field == "speed" && n > 4 || field == "card_type" && n > 3 ||
				field == "expire_seconds" && (n == 0 || n > 2592000) || field == "limit" && (n == 0 || n > 30) {
				return nil, fmt.Errorf("--%s out of range", flag)
			}
			params[field] = n
			continue
		}
		value, _ := flags.GetString(flag)
		if strings.TrimSpace(value) == "" {
			return nil, fmt.Errorf("--%s must not be empty", flag)
		}
		params[field] = value
		switch field {
		case "openid_list":
			ids := strings.Split(value, ",")
			if len(ids) > 20 {
				return nil, fmt.Errorf("at most 20 openids")
			}
			for i, id := range ids {
				ids[i] = strings.TrimSpace(id)
				if ids[i] == "" {
					return nil, fmt.Errorf("empty openid")
				}
			}
			params[field] = ids
		}
	}
	return params, nil
}

func containsCredential(value any) bool {
	switch v := value.(type) {
	case []any:
		for _, item := range v {
			if containsCredential(item) {
				return true
			}
		}
	case map[string]any:
		for name, item := range v {
			key := strings.ToLower(strings.NewReplacer("_", "", "-", "", " ", "").Replace(name))
			// Reject token/secret suffixes, including refresh_token and
			// authorizer_access_token, at every depth.
			credentialName := strings.HasSuffix(key, "token") || strings.HasSuffix(key, "secret") ||
				key == "secretkey" || key == "clientsecret" || key == "clientsecretkey" ||
				key == "privatekey" || key == "accesskey" || key == "password" ||
				key == "authorization" || key == "cookie" || key == "apikey"
			if credentialName || containsCredential(item) {
				return true
			}
		}
	}
	return false
}

func readAvatar(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	const limit = 5 << 20
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(b) > limit {
		return nil, fmt.Errorf("invalid avatar size")
	}
	switch http.DetectContentType(b) {
	case "image/jpeg", "image/png":
		return b, nil
	default:
		return nil, fmt.Errorf("invalid avatar format")
	}
}

func runOperation(cmd *cobra.Command, op mpapi.Operation) error {
	params, err := operationParams(cmd, op)
	if err != nil {
		return fail(ExitBadArgs, "E_VALIDATION", err.Error(), false)
	}
	alias, _ := cmd.Flags().GetString("account")
	preview := map[string]any{"request": params, "endpoint": op.Path}
	var avatar []byte
	if check := operationChecks[op.Name]; check != nil {
		if err := check(params); err != nil {
			return fail(ExitBadArgs, "E_VALIDATION", err.Error(), false)
		}
	}
	if path, ok := params["avatar"].(string); ok {
		avatar, err = readAvatar(path)
		if err != nil || len(avatar) == 0 {
			return fail(ExitBadArgs, "E_VALIDATION", "expected a JPEG or PNG avatar of at most 5 MiB", false)
		}
		preview["sha256"] = fmt.Sprintf("%x", sha256.Sum256(avatar))
		delete(params, "avatar")
	}
	operation := ""
	if op.Write {
		operation = strings.ReplaceAll(op.Name, " ", ".")
	}
	return withOfficialClient(alias, operation, preview, func(client *mpapi.Client, token, account string) error {
		if op.Fields == "appid:auto" {
			params["appid"] = preview["app_id"]
		}
		result, err := client.RunOperation(apiCtx(), token, op, params, avatar)
		if err != nil {
			return handleError(err)
		}
		return printData(markUntrusted(map[string]any{"account": account, "result": result}, "result"))
	})
}

// Bind writes to a resolved target before any network request, including token refresh.
func withOfficialClient(alias, operation string, preview map[string]any, run func(*mpapi.Client, string, string) error) error {
	cfg, target, err := resolveAccount(alias)
	if err != nil {
		return fail(ExitBadArgs, "E_CONFIG", err.Error(), false)
	}
	client, err := apiClient(cfg)
	if err != nil {
		return fail(ExitBadArgs, "E_CONFIG", "invalid API or proxy configuration", false)
	}
	if operation != "" {
		preview["account"], preview["app_id"] = target.Alias, target.AppID
		ok, err := confirmWrite(operation, map[string]any{"api_base": cfg.APIBase, "proxy": cfg.APIProxy, "preview": preview}, preview)
		if !ok || err != nil {
			return err
		}
	}
	latestCfg, latestTarget, err := resolveAccount(alias)
	if err != nil {
		return fail(ExitBadArgs, "E_CONFIG", err.Error(), false)
	}
	if latestCfg.APIBase != cfg.APIBase || latestCfg.APIProxy != cfg.APIProxy ||
		latestTarget.AppID != target.AppID || latestTarget.AppSecret != target.AppSecret {
		return fail(ExitConflict, "E_CONFLICT", "account changed; retry from preview", false)
	}
	// Use the exact account and API configuration captured before confirmation.
	// Re-resolving the alias here could send a token request to a replacement
	// account before the mismatch is noticed.
	_, account, token, err := accessTokenForResolved(cfg, target)
	if err != nil {
		return handleError(err)
	}
	return run(client, token, account.Alias)
}
