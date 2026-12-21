package mpapi

func init() {
	Operations = append(Operations, []Operation{
		{"ops quota get", "POST", "/cgi-bin/openapi/quota/get", "cgi_path", "Read API quota", false},
		{"ops quota clear", "POST", "/cgi-bin/clear_quota", "appid:auto", "Reset the selected account API quota", true},
		{"ops api-ip", "GET", "/cgi-bin/get_api_domain_ip", "", "Get API server IP ranges", false},
		{"ops callback-ip", "GET", "/cgi-bin/getcallbackip", "", "Get callback server IP ranges", false},
		{"shortcode generate", "POST", "/cgi-bin/shorten/gen", "long_data expire_seconds", "Create a short key", true},
		{"shortcode fetch", "POST", "/cgi-bin/shorten/fetch", "short_key", "Resolve a short key", false},
	}...)
}
