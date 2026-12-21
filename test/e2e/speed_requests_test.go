package e2e

import (
	"testing"
)

func TestSpeedRequests(t *testing.T) {
	checkOfficialRequests(t, []officialRequest{
		{"read", "/cgi-bin/message/mass/speed/get", `{}`, "", []string{"message", "mass", "speed-get"}, false},
		{"speed", "/cgi-bin/message/mass/speed/set", `{"speed":0}`, "", []string{"message", "mass", "speed-set", "--speed", "0"}, true},
	})
}

func TestSpeedInvalidRequests(t *testing.T) {
	home := t.TempDir()
	for _, args := range [][]string{
		{"message", "mass", "speed-set"},
		{"message", "mass", "speed-set", "--speed", "5"},
	} {
		r := runCLI(home, nil, append(args, "--dangerous", "--dry-run")...)
		if e := decodeEnvelope(t, r.Stdout); e.Error == nil || e.Error.Code != "E_VALIDATION" {
			t.Fatalf("%v: %s", args, r.Stdout)
		}
	}
}
