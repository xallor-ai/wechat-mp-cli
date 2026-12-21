package mpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
)

// Operation describes a fixed WeChat endpoint. CLI arguments cannot override the
// method, path, or authentication query. POST also covers read-only lookups.
type Operation struct {
	Name, Method, Path, Fields, Summary string
	Write                               bool
}

// Feature packages register their fixed endpoints before the CLI initializes.
var Operations []Operation

func (c *Client) RunOperation(ctx context.Context, token string, op Operation, params map[string]any, avatar []byte) (map[string]any, error) {
	if op.Method != http.MethodGet && op.Method != http.MethodPost {
		return nil, fmt.Errorf("unsupported HTTP method")
	}
	if _, exists := params["access_token"]; exists {
		return nil, fmt.Errorf("credentials cannot override authentication")
	}
	if op.Name == "customer avatar" {
		account, ok := params["kf_account"].(string)
		if !ok || strings.TrimSpace(account) == "" || len(avatar) == 0 {
			return nil, fmt.Errorf("avatar requires an account and file")
		}
		return c.uploadAvatar(ctx, token, op.Path, account, avatar)
	}
	var result operationResult
	if op.Method == http.MethodGet {
		query := url.Values{"access_token": {token}}
		for key, value := range params {
			query.Set(key, fmt.Sprint(value))
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+op.Path+"?"+query.Encode(), nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", c.UserAgent)
		if err := c.do(req, &result); err != nil {
			return nil, err
		}
	} else if err := c.postJSON(ctx, token, op.Path, params, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Decode before float64 rounding: message IDs can exceed 2^53.
type operationResult map[string]any

func (r *operationResult) UnmarshalJSON(data []byte) error {
	var fields map[string]any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&fields); err != nil {
		return err
	}
	stringifyIDs(fields)
	*r = fields
	return nil
}

func stringifyIDs(value any) {
	switch data := value.(type) {
	case map[string]any:
		for key, item := range data {
			if ids, ok := item.([]any); ok && key == "tagid_list" {
				for i, id := range ids {
					if n, ok := id.(json.Number); ok {
						ids[i] = n.String()
					}
				}
			}
			if n, ok := item.(json.Number); ok && isIDField(key) {
				data[key] = n.String()
			} else {
				stringifyIDs(item)
			}
		}
	case []any:
		for _, item := range data {
			stringifyIDs(item)
		}
	}
}

func isIDField(key string) bool {
	switch strings.ToLower(key) {
	case "id", "tid", "kid", "categoryid", "appid", "articleid", "kf_id", "menuid", "msgid", "openid", "publishid", "templateid", "userid":
		return true
	default:
		return strings.HasSuffix(strings.ToLower(key), "_id")
	}
}

func (c *Client) uploadAvatar(ctx context.Context, token, path, account string, data []byte) (map[string]any, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	filename := "avatar.jpg"
	if http.DetectContentType(data) == "image/png" {
		filename = "avatar.png"
	}
	part, err := writer.CreateFormFile("media", filename)
	if err != nil {
		return nil, err
	}
	if _, err = part.Write(data); err != nil {
		return nil, err
	}
	if err = writer.Close(); err != nil {
		return nil, err
	}
	q := url.Values{"access_token": {token}, "kf_account": {account}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+path+"?"+q.Encode(), &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("User-Agent", c.UserAgent)
	var result operationResult
	if err := c.do(req, &result); err != nil {
		return nil, err
	}
	return result, nil
}
