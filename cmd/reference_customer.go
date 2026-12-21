package cmd

func init() {
	commandExamples["message autoreply"] = []string{"wechat-mp-cli message autoreply --compact"}
	commandExamples["message custom send"] = []string{"wechat-mp-cli message custom send --json-file ./request.json --dangerous --dry-run --compact", "wechat-mp-cli message custom send --json-file ./request.json --dangerous --confirm <confirm_token> --compact"}
	commandExamples["message custom typing"] = []string{"wechat-mp-cli message custom typing --touser OPENID --command Typing --dangerous --dry-run --compact", "wechat-mp-cli message custom typing --touser OPENID --command Typing --dangerous --confirm <confirm_token> --compact"}
	commandExamples["customer list"] = []string{"wechat-mp-cli customer list --compact"}
	commandExamples["customer online"] = []string{"wechat-mp-cli customer online --compact"}
	commandExamples["customer add"] = []string{"wechat-mp-cli customer add --kf-account agent@example --nickname Agent --dangerous --dry-run --compact", "wechat-mp-cli customer add --kf-account agent@example --nickname Agent --dangerous --confirm <confirm_token> --compact"}
	commandExamples["customer update"] = []string{"wechat-mp-cli customer update --kf-account agent@example --nickname Agent --dangerous --dry-run --compact", "wechat-mp-cli customer update --kf-account agent@example --nickname Agent --dangerous --confirm <confirm_token> --compact"}
	commandExamples["customer delete"] = []string{"wechat-mp-cli customer delete --kf-account agent@example --dangerous --dry-run --compact", "wechat-mp-cli customer delete --kf-account agent@example --dangerous --confirm <confirm_token> --compact"}
	commandExamples["customer invite"] = []string{"wechat-mp-cli customer invite --kf-account agent@example --invite-wx agent --dangerous --dry-run --compact", "wechat-mp-cli customer invite --kf-account agent@example --invite-wx agent --dangerous --confirm <confirm_token> --compact"}
	commandExamples["customer avatar"] = []string{"wechat-mp-cli customer avatar --kf-account agent@example --avatar ./photo.jpg --dangerous --dry-run --compact", "wechat-mp-cli customer avatar --kf-account agent@example --avatar ./photo.jpg --dangerous --confirm <confirm_token> --compact"}
	commandExamples["customer session create"] = []string{"wechat-mp-cli customer session create --kf-account agent@example --openid OPENID --dangerous --dry-run --compact", "wechat-mp-cli customer session create --kf-account agent@example --openid OPENID --dangerous --confirm <confirm_token> --compact"}
	commandExamples["customer session close"] = []string{"wechat-mp-cli customer session close --kf-account agent@example --openid OPENID --dangerous --dry-run --compact", "wechat-mp-cli customer session close --kf-account agent@example --openid OPENID --dangerous --confirm <confirm_token> --compact"}
	commandExamples["customer session get"] = []string{"wechat-mp-cli customer session get --openid OPENID --compact"}
	commandExamples["customer session list"] = []string{"wechat-mp-cli customer session list --kf-account agent@example --compact"}
	commandExamples["customer session waiting"] = []string{"wechat-mp-cli customer session waiting --compact"}
}
