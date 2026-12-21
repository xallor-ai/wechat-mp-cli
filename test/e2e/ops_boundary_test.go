package e2e

func init() {
	boundaryCases = append(boundaryCases, []boundaryCase{
		{name: "ops quota get", write: false, args: []string{"ops", "quota", "get", "--cgi-path", "/cgi-bin/draft/add"}},
		{name: "ops quota clear", write: true, args: []string{"ops", "quota", "clear", "--dangerous"}},
		{name: "ops api-ip", write: false, args: []string{"ops", "api-ip"}},
		{name: "ops callback-ip", write: false, args: []string{"ops", "callback-ip"}},
		{name: "shortcode generate", write: true, args: []string{"shortcode", "generate", "--long-data", "example", "--expire-seconds", "86400", "--dangerous"}},
		{name: "shortcode fetch", write: false, args: []string{"shortcode", "fetch", "--short-key", "SHORTKEY"}},
	}...)
}
