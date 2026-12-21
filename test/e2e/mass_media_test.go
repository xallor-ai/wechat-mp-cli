package e2e

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// Compare final wire bodies, including the audience. Neither the CLI account
// alias nor confirmation metadata belongs in a WeChat request.
func TestMassMediaRequests(t *testing.T) {
	for _, endpoint := range []string{"sendall", "send", "preview"} {
		var recipient string
		var target []string
		switch endpoint {
		case "sendall":
			recipient = `"filter":{"is_to_all":false,"tag_id":9}`
			target = []string{"--tag-id", "9"}
		case "send":
			recipient = `"touser":["a","b"]`
			target = []string{"--openids", "a,b"}
		case "preview":
			recipient = `"touser":"a"`
			target = []string{"--openid", "a"}
		}
		for _, tc := range []struct {
			name, fragment string
			flags          []string
		}{
			{"news", `"mpnews":{"media_id":"N"},"msgtype":"mpnews"`, []string{"--mpnews-media-id", "N"}},
			{"text", `"text":{"content":"Hello"},"msgtype":"text"`, []string{"--text", "Hello"}},
			{"voice", `"voice":{"media_id":"V"},"msgtype":"voice"`, []string{"--voice-media-id", "V"}},
			{"video", `"mpvideo":{"media_id":"M"},"msgtype":"mpvideo"`, []string{"--video-media-id", "M"}},
			{"card", `"wxcard":{"card_id":"C"},"msgtype":"wxcard"`, []string{"--card-id", "C"}},
			{"image", `"images":{"media_ids":["I","J"]},"msgtype":"image"`, []string{"--image-media-id", "I", "--image-media-id", "J"}},
			{"music", `"music":{"media_id":"A"},"msgtype":"music"`, []string{"--music-media-id", "A"}},
		} {
			if tc.name == "music" && endpoint != "preview" {
				continue
			}
			if tc.name == "image" && endpoint == "preview" {
				tc.fragment = `"image":{"media_id":"I"},"msgtype":"image"`
				tc.flags = tc.flags[:2]
			}
			args := append([]string{"message", "mass", endpoint}, target...)
			checkOfficialRequests(t, []officialRequest{{endpoint + "_" + tc.name, "/cgi-bin/message/mass/" + endpoint, "{" + recipient + "," + tc.fragment + "}", "", append(args, tc.flags...), true}})
		}
	}
}
func TestMassMediaRefusesUnconfirmedChanges(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits.Add(1); fmt.Fprint(w, `{"errcode":0}`) }))
	defer srv.Close()
	home := t.TempDir()
	env := map[string]string{"WECHAT_MP_CLI_API_BASE": srv.URL}
	invoke := func(args ...string) cmdResult {
		return runCLI(home, env, append([]string{"message", "mass"}, args...)...)
	}
	dry := decodeOK(t, invoke("sendall", "--tag-id", "7", "--voice-media-id", "X", "--dangerous", "--dry-run"))
	token := dry["confirm_token"].(string)
	for _, args := range [][]string{
		{"sendall", "--tag-id", "7", "--voice-media-id", "Y", "--dangerous", "--confirm", token},
		{"sendall", "--to-all", "--voice-media-id", "X", "--dangerous", "--confirm", token},
		{"sendall", "--tag-id", "7", "--music-media-id", "M", "--dangerous", "--dry-run"},
		{"sendall", "--tag-id", "7", "--image-media-id", "", "--dangerous", "--dry-run"},
		{"sendall", "--tag-id", "7", "--text", "a", "--voice-media-id", "X", "--dangerous", "--dry-run"},
		{"preview", "--openid", "a", "--towxname", "b", "--voice-media-id", "V", "--dangerous", "--dry-run"},
		{"preview", "--openid", "a", "--image-media-id", "I", "--image-media-id", "J", "--dangerous", "--dry-run"},
		{"send", "--openids", "a,a", "--voice-media-id", "V", "--dangerous", "--dry-run"},
	} {
		if r := invoke(args...); r.ExitCode == 0 {
			t.Fatal("unexpected success", args)
		}
	}
	for _, args := range [][]string{
		{"sendall", "--tag-id", "7", "--text", "A", "--mpnews-media-id", "N", "--dangerous", "--dry-run"},
		{"sendall", "--tag-id", "7", "--voice-media-id", "V", "--card-id", "C", "--dangerous", "--dry-run"},
	} {
		r := invoke(args...)
		if e := decodeEnvelope(t, r.Stdout); r.ExitCode == 0 || e.Error == nil || e.Error.Code != "E_VALIDATION" {
			t.Fatalf("wrong conflicting body result: %s", r.Stdout)
		}
	}
	if hits.Load() != 0 {
		t.Fatalf("unexpected %d HTTP requests", hits.Load())
	}
}
