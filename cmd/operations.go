package cmd

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/fatecannotbealtered/wechat-mp-cli/internal/mpapi"
	"github.com/spf13/cobra"
)

// Fields prefixed with @ describe a structured request file. A trailing ?
// denotes an optional flag. Scalar requests expose each field separately.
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
			value, ok := params[key]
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
		if op.Name == "message custom send" {
			kind, _ := params["msgtype"].(string)
			content, _ := params[kind].(map[string]any)
			if len(content) == 0 {
				return nil, fmt.Errorf("missing message body for msgtype")
			}
			if kind == "text" {
				s, _ := content["content"].(string)
				if strings.TrimSpace(s) == "" {
					return nil, fmt.Errorf("text.content is required")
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
		case "article_type":
			if value != "news" && value != "newspic" {
				return nil, fmt.Errorf("expected news or newspic")
			}
		case "command":
			if value != "Typing" && value != "CancelTyping" {
				return nil, fmt.Errorf("expected Typing or CancelTyping")
			}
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
			if strings.HasSuffix(key, "token") || strings.HasSuffix(key, "secret") || key == "password" || key == "authorization" || key == "cookie" || key == "apikey" || containsCredential(item) {
				return true
			}
		}
	}
	return false
}

func runOperation(cmd *cobra.Command, op mpapi.Operation) error {
	params, err := operationParams(cmd, op)
	if err != nil {
		return fail(ExitBadArgs, "E_VALIDATION", err.Error(), false)
	}
	alias, _ := cmd.Flags().GetString("account")
	preview := map[string]any{"request": params, "endpoint": op.Path}
	var avatar []byte
	if op.Name == "customer avatar" {
		avatar, err = os.ReadFile(params["avatar"].(string))
		if err != nil || len(avatar) == 0 {
			return fail(ExitBadArgs, "E_VALIDATION", "expected a nonempty --avatar image file", false)
		}
		preview["sha256"] = fmt.Sprintf("%x", sha256.Sum256(avatar))
		delete(params, "avatar")
	}
	operation := ""
	if op.Write {
		operation = strings.ReplaceAll(op.Name, " ", ".")
	}
	return withOfficialClient(alias, operation, preview, func(client *mpapi.Client, token, account string) error {
		if op.Name == "ops quota clear" {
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
	if operation != "" {
		preview["account"], preview["app_id"] = target.Alias, target.AppID
		ok, err := confirmWrite(operation, map[string]any{"api_base": cfg.APIBase, "preview": preview}, preview)
		if !ok || err != nil {
			return err
		}
	}
	current, account, token, err := accessToken(target.Alias)
	if err != nil {
		return fail(ExitBadArgs, "E_CONFIG", err.Error(), false)
	}
	if current.APIBase != cfg.APIBase || account.AppID != target.AppID {
		return fail(ExitConflict, "E_CONFLICT", "account changed; retry from preview", false)
	}
	client, err := apiClient(current)
	if err != nil {
		return handleError(err)
	}
	return run(client, token, account.Alias)
}
