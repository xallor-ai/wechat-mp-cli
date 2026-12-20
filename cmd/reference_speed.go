package cmd

func init() {
	commandExamples["message mass speed-get"] = []string{"wechat-mp-cli message mass speed-get --compact"}
	commandExamples["message mass speed-set"] = []string{"wechat-mp-cli message mass speed-set --speed 1 --dangerous --dry-run --compact", "wechat-mp-cli message mass speed-set --speed 1 --dangerous --confirm <confirm_token> --compact"}
}
