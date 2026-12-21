package cmd

import "testing"

func TestAnalyticsWindows(t *testing.T) {
	for _, tc := range []struct{ path, last, over string }{
		{"getupstreammsg", "07", "08"}, {"getupstreammsgdist", "15", "16"}, {"getinterfacesummary", "30", "31"}, {"getinterfacesummaryhour", "01", "02"},
	} {
		check := func(end string) error {
			return validateDateRangeForPath("/datacube/"+tc.path, "2026-01-01", "2026-01-"+end)
		}
		if check(tc.last) != nil || check(tc.over) == nil {
			t.Error(tc.path)
		}
	}
}
