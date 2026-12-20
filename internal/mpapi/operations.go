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

var Operations = []Operation{
	{"draft product-card", "POST", "/channels/ec/service/product/getcardinfo", "product_id article_type card_type", "Get a product key or card DOM", false},
	{"message mass speed-get", "POST", "/cgi-bin/message/mass/speed/get", "", "Read broadcast speed", false},
	{"message mass speed-set", "POST", "/cgi-bin/message/mass/speed/set", "speed", "Change broadcast speed", true},
	{"menu legacy-get", "GET", "/cgi-bin/menu/get", "", "Get custom and conditional menus", false},
	{"menu delconditional", "POST", "/cgi-bin/menu/delconditional", "menuid", "Delete a conditional menu", true},
	{"menu trymatch", "POST", "/cgi-bin/menu/trymatch", "user_id", "Test menu matching for a user", false},
	{"user remark", "POST", "/cgi-bin/user/info/updateremark", "openid remark", "Change a follower remark", true},
	{"user blacklist list", "POST", "/cgi-bin/tags/members/getblacklist", "begin_openid?", "List blocked followers", false},
	{"user blacklist add", "POST", "/cgi-bin/tags/members/batchblacklist", "openid_list", "Block up to 20 followers", true},
	{"user blacklist remove", "POST", "/cgi-bin/tags/members/batchunblacklist", "openid_list", "Unblock up to 20 followers", true},
	{"user tags", "POST", "/cgi-bin/tags/getidlist", "openid", "Read follower tag IDs", false},
	{"message autoreply", "GET", "/cgi-bin/get_current_autoreply_info", "", "Read auto-reply rules", false},
	{"message template send", "POST", "/cgi-bin/message/template/send", "@touser template_id data", "Send a service template message", true},
	{"message template subscribe", "POST", "/cgi-bin/message/template/subscribe", "@touser template_id scene title data", "Send a one-time subscription message", true},
	{"message template list", "GET", "/cgi-bin/template/get_all_private_template", "", "List private templates", false},
	{"message template add", "POST", "/cgi-bin/template/api_add_template", "@template_id_short keyword_name_list", "Add a private template", true},
	{"message template delete", "POST", "/cgi-bin/template/del_private_template", "template_id", "Delete a private template", true},
	{"message template industry-get", "GET", "/cgi-bin/template/get_industry", "", "Read template industries", false},
	{"message template industry-set", "POST", "/cgi-bin/template/api_set_industry", "industry_id1 industry_id2", "Set template industries", true},
	{"message subscription send", "POST", "/cgi-bin/message/subscribe/bizsend", "@touser template_id data", "Send a subscription notification", true},
	{"message subscription list", "GET", "/wxaapi/newtmpl/gettemplate", "", "List subscription templates", false},
	{"message subscription titles", "GET", "/wxaapi/newtmpl/getpubtemplatetitles", "ids start limit", "List public template titles", false},
	{"message subscription keywords", "GET", "/wxaapi/newtmpl/getpubtemplatekeywords", "tid", "Read public template keywords", false},
	{"message subscription add", "POST", "/wxaapi/newtmpl/addtemplate", "@tid kidList sceneDesc", "Add a subscription template", true},
	{"message subscription delete", "POST", "/wxaapi/newtmpl/deltemplate", "priTmplId", "Delete a subscription template", true},
	{"message custom send", "POST", "/cgi-bin/message/custom/send", "@touser msgtype", "Send a customer service message", true},
	{"message custom typing", "POST", "/cgi-bin/message/custom/typing", "touser command", "Set or cancel typing", true},
	{"customer list", "GET", "/cgi-bin/customservice/getkflist", "", "List customer service accounts", false},
	{"customer online", "GET", "/cgi-bin/customservice/getonlinekflist", "", "List online agents", false},
	{"customer add", "POST", "/customservice/kfaccount/add", "kf_account nickname", "Add a customer service account", true},
	{"customer update", "POST", "/customservice/kfaccount/update", "kf_account nickname", "Rename a customer service account", true},
	{"customer delete", "POST", "/customservice/kfaccount/del", "kf_account", "Delete a customer service account", true},
	{"customer invite", "POST", "/customservice/kfaccount/inviteworker", "kf_account invite_wx", "Invite a customer service agent", true},
	{"customer avatar", "POST", "/customservice/kfaccount/uploadheadimg", "kf_account avatar", "Upload an agent avatar", true},
	{"customer session create", "POST", "/customservice/kfsession/create", "kf_account openid", "Assign a customer conversation", true},
	{"customer session close", "POST", "/customservice/kfsession/close", "kf_account openid", "Close a customer conversation", true},
	{"customer session get", "GET", "/customservice/kfsession/getsession", "openid", "Read customer session", false},
	{"customer session list", "GET", "/customservice/kfsession/getsessionlist", "kf_account", "List agent conversations", false},
	{"customer session waiting", "GET", "/customservice/kfsession/getwaitcase", "", "List waiting customers", false},
	{"ops quota get", "POST", "/cgi-bin/openapi/quota/get", "cgi_path", "Read API quota", false},
	{"ops quota clear", "POST", "/cgi-bin/clear_quota", "", "Reset the selected account API quota", true},
	{"ops api-ip", "GET", "/cgi-bin/get_api_domain_ip", "", "Get API server IP ranges", false},
	{"ops callback-ip", "GET", "/cgi-bin/getcallbackip", "", "Get callback server IP ranges", false},
	{"shortcode generate", "POST", "/cgi-bin/shorten/gen", "long_data expire_seconds", "Create a short key", true},
	{"shortcode fetch", "POST", "/cgi-bin/shorten/fetch", "short_key", "Resolve a short key", false},
}

func (c *Client) RunOperation(ctx context.Context, token string, op Operation, params map[string]any, avatar []byte) (map[string]any, error) {
	if op.Name == "customer avatar" {
		return c.uploadAvatar(ctx, token, op.Path, params["kf_account"].(string), avatar)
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
			if n, ok := item.(json.Number); ok && strings.HasSuffix(strings.ToLower(key), "id") {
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

func (c *Client) uploadAvatar(ctx context.Context, token, path, account string, data []byte) (map[string]any, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("media", "avatar.jpg")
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
	var result map[string]any
	if err := c.do(req, &result); err != nil {
		return nil, err
	}
	return result, nil
}
