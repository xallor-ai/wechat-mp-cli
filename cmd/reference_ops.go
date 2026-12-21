package cmd

func init() {
	commandExamples["ops quota get"] = []string{"wechat-mp-cli ops quota get --cgi-path /cgi-bin/draft/add --compact"}
	commandExamples["ops quota clear"] = []string{"wechat-mp-cli ops quota clear --dangerous --dry-run --compact", "wechat-mp-cli ops quota clear --dangerous --confirm <confirm_token> --compact"}
	commandExamples["ops api-ip"] = []string{"wechat-mp-cli ops api-ip --compact"}
	commandExamples["ops callback-ip"] = []string{"wechat-mp-cli ops callback-ip --compact"}
	commandExamples["shortcode generate"] = []string{"wechat-mp-cli shortcode generate --long-data example --expire-seconds 86400 --dangerous --dry-run --compact", "wechat-mp-cli shortcode generate --long-data example --expire-seconds 86400 --dangerous --confirm <confirm_token> --compact"}
	commandExamples["shortcode fetch"] = []string{"wechat-mp-cli shortcode fetch --short-key SHORTKEY --compact"}
}
