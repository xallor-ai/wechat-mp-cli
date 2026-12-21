package cmd

func init() {
	commandExamples["message template send"] = []string{"wechat-mp-cli message template send --json-file ./request.json --dangerous --dry-run --compact", "wechat-mp-cli message template send --json-file ./request.json --dangerous --confirm <confirm_token> --compact"}
	commandExamples["message template subscribe"] = []string{"wechat-mp-cli message template subscribe --json-file ./request.json --dangerous --dry-run --compact", "wechat-mp-cli message template subscribe --json-file ./request.json --dangerous --confirm <confirm_token> --compact"}
	commandExamples["message template list"] = []string{"wechat-mp-cli message template list --compact"}
	commandExamples["message template add"] = []string{"wechat-mp-cli message template add --json-file ./request.json --dangerous --dry-run --compact", "wechat-mp-cli message template add --json-file ./request.json --dangerous --confirm <confirm_token> --compact"}
	commandExamples["message template delete"] = []string{"wechat-mp-cli message template delete --template-id TEMPLATE --dangerous --dry-run --compact", "wechat-mp-cli message template delete --template-id TEMPLATE --dangerous --confirm <confirm_token> --compact"}
	commandExamples["message template industry-get"] = []string{"wechat-mp-cli message template industry-get --compact"}
	commandExamples["message template industry-set"] = []string{"wechat-mp-cli message template industry-set --industry-id1 1 --industry-id2 2 --dangerous --dry-run --compact", "wechat-mp-cli message template industry-set --industry-id1 1 --industry-id2 2 --dangerous --confirm <confirm_token> --compact"}
	commandExamples["message subscription send"] = []string{"wechat-mp-cli message subscription send --json-file ./request.json --dangerous --dry-run --compact", "wechat-mp-cli message subscription send --json-file ./request.json --dangerous --confirm <confirm_token> --compact"}
	commandExamples["message subscription list"] = []string{"wechat-mp-cli message subscription list --compact"}
	commandExamples["message subscription categories"] = []string{"wechat-mp-cli message subscription categories --compact"}
	commandExamples["message subscription titles"] = []string{"wechat-mp-cli message subscription titles --ids 1 --start 0 --limit 10 --compact"}
	commandExamples["message subscription keywords"] = []string{"wechat-mp-cli message subscription keywords --tid 100 --compact"}
	commandExamples["message subscription add"] = []string{"wechat-mp-cli message subscription add --json-file ./request.json --dangerous --dry-run --compact", "wechat-mp-cli message subscription add --json-file ./request.json --dangerous --confirm <confirm_token> --compact"}
	commandExamples["message subscription delete"] = []string{"wechat-mp-cli message subscription delete --template-id TEMPLATE --dangerous --dry-run --compact", "wechat-mp-cli message subscription delete --template-id TEMPLATE --dangerous --confirm <confirm_token> --compact"}
}
