package cmd

func init() {
	commandExamples["menu legacy-get"] = []string{"wechat-mp-cli menu legacy-get --compact"}
	commandExamples["menu delconditional"] = []string{"wechat-mp-cli menu delconditional --menuid 100 --dangerous --dry-run --compact", "wechat-mp-cli menu delconditional --menuid 100 --dangerous --confirm <confirm_token> --compact"}
	commandExamples["menu trymatch"] = []string{"wechat-mp-cli menu trymatch --user-id OPENID --compact"}
}
