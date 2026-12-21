package cmd

func init() {
	commandExamples["user remark"] = []string{"wechat-mp-cli user remark --openid OPENID --remark VIP --dangerous --dry-run --compact", "wechat-mp-cli user remark --openid OPENID --remark VIP --dangerous --confirm <confirm_token> --compact"}
	commandExamples["user blacklist list"] = []string{"wechat-mp-cli user blacklist list --compact"}
	commandExamples["user blacklist add"] = []string{"wechat-mp-cli user blacklist add --openid-list OID1,OID2 --dangerous --dry-run --compact", "wechat-mp-cli user blacklist add --openid-list OID1,OID2 --dangerous --confirm <confirm_token> --compact"}
	commandExamples["user blacklist remove"] = []string{"wechat-mp-cli user blacklist remove --openid-list OID1,OID2 --dangerous --dry-run --compact", "wechat-mp-cli user blacklist remove --openid-list OID1,OID2 --dangerous --confirm <confirm_token> --compact"}
	commandExamples["user tags"] = []string{"wechat-mp-cli user tags --openid OPENID --compact"}
}
