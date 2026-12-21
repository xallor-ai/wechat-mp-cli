package e2e

func init() {
	boundaryCases = append(boundaryCases, []boundaryCase{
		{name: "analytics message daily", write: false, args: []string{"analytics", "message", "daily", "--begin-date", "2025-01-01", "--end-date", "2025-01-01"}},
		{name: "analytics message hour", write: false, args: []string{"analytics", "message", "hour", "--begin-date", "2025-01-01", "--end-date", "2025-01-01"}},
		{name: "analytics message week", write: false, args: []string{"analytics", "message", "week", "--begin-date", "2025-01-01", "--end-date", "2025-01-01"}},
		{name: "analytics message month", write: false, args: []string{"analytics", "message", "month", "--begin-date", "2025-01-01", "--end-date", "2025-01-01"}},
		{name: "analytics message dist", write: false, args: []string{"analytics", "message", "dist", "--begin-date", "2025-01-01", "--end-date", "2025-01-01"}},
		{name: "analytics message dist-week", write: false, args: []string{"analytics", "message", "dist-week", "--begin-date", "2025-01-01", "--end-date", "2025-01-01"}},
		{name: "analytics message dist-month", write: false, args: []string{"analytics", "message", "dist-month", "--begin-date", "2025-01-01", "--end-date", "2025-01-01"}},
		{name: "analytics interface summary", write: false, args: []string{"analytics", "interface", "summary", "--begin-date", "2025-01-01", "--end-date", "2025-01-01"}},
		{name: "analytics interface summary-hour", write: false, args: []string{"analytics", "interface", "summary-hour", "--begin-date", "2025-01-01", "--end-date", "2025-01-01"}},
	}...)
}
