package cmd

func init() {
	commandExamples["analytics message daily"] = []string{"wechat-mp-cli analytics message daily --begin-date 2025-01-01 --end-date 2025-01-01 --compact"}
	commandOutputSchemas["analytics message daily"] = "datacube"
	commandExamples["analytics message hour"] = []string{"wechat-mp-cli analytics message hour --begin-date 2025-01-01 --end-date 2025-01-01 --compact"}
	commandOutputSchemas["analytics message hour"] = "datacube"
	commandExamples["analytics message week"] = []string{"wechat-mp-cli analytics message week --begin-date 2025-01-01 --end-date 2025-01-01 --compact"}
	commandOutputSchemas["analytics message week"] = "datacube"
	commandExamples["analytics message month"] = []string{"wechat-mp-cli analytics message month --begin-date 2025-01-01 --end-date 2025-01-01 --compact"}
	commandOutputSchemas["analytics message month"] = "datacube"
	commandExamples["analytics message dist"] = []string{"wechat-mp-cli analytics message dist --begin-date 2025-01-01 --end-date 2025-01-01 --compact"}
	commandOutputSchemas["analytics message dist"] = "datacube"
	commandExamples["analytics message dist-week"] = []string{"wechat-mp-cli analytics message dist-week --begin-date 2025-01-01 --end-date 2025-01-01 --compact"}
	commandOutputSchemas["analytics message dist-week"] = "datacube"
	commandExamples["analytics message dist-month"] = []string{"wechat-mp-cli analytics message dist-month --begin-date 2025-01-01 --end-date 2025-01-01 --compact"}
	commandOutputSchemas["analytics message dist-month"] = "datacube"
	commandExamples["analytics interface summary"] = []string{"wechat-mp-cli analytics interface summary --begin-date 2025-01-01 --end-date 2025-01-01 --compact"}
	commandOutputSchemas["analytics interface summary"] = "datacube"
	commandExamples["analytics interface summary-hour"] = []string{"wechat-mp-cli analytics interface summary-hour --begin-date 2025-01-01 --end-date 2025-01-01 --compact"}
	commandOutputSchemas["analytics interface summary-hour"] = "datacube"
}
