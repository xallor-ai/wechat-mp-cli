package cmd

import "testing"

func TestOperationRedaction(t *testing.T) {
	const url = "GET /?access_token=secret&x=1 failed; access_token=second"
	if got := redactAccessToken(url); got != "GET /?access_token=***&x=1 failed; access_token=***" {
		t.Fatal("transport error did not redact all query credentials")
	}
	for _, field := range []string{"data", "text"} {
		input := map[string]any{field: []any{map[string]any{"authorizer_access_token": "hidden"}}}
		if !containsCredential(input) {
			t.Fatal("credential in " + field + " was accepted")
		}
	}
}
