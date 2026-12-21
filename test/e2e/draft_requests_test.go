package e2e

import (
	"strings"
	"testing"
)

func TestDraftRequests(t *testing.T) {
	news := `{"pic_crop_1_1":"0_0_1_1","cover_info":{"crop_percent_list":[{"ratio":"1_1"}]},"title":"one","content":"text","thumb_media_id":"cover","product_info":{"footer_product_info":{"product_key":"KEY"}}}`
	pic := `{"title":"two","article_type":"newspic","content":"caption","image_info":{"image_list":[{"image_media_id":"img"}]},"cover_info":{"crop_percent_list":[{"ratio":"16_9","x1":"0","y1":"0.15","x2":"1","y2":"0.85"}]}}`
	checkOfficialRequests(t, []officialRequest{
		{"create", "/cgi-bin/draft/add", `{"articles":[` + news + "," + pic + "]}", "[" + news + "," + pic + "]", []string{"draft", "create", "--articles-file"}, true},
		{"update", "/cgi-bin/draft/update", `{"articles":` + pic + `,"media_id":"draft","index":1}`, pic, []string{"draft", "update", "--media-id", "draft", "--index", "1", "--article-file"}, true},
		{"product", "/channels/ec/service/product/getcardinfo", `{"product_id":"123","article_type":"news","card_type":0}`, "", []string{"draft", "product-card", "--product-id", "123", "--article-type", "news", "--card-type", "0"}, false},
	})
}

func TestDraftUnsafeRequests(t *testing.T) {
	home := t.TempDir()
	for _, tc := range []struct {
		args    []string
		payload string
	}{
		{[]string{"draft", "update", "--media-id", "D", "--article-file"}, `{"title":"P","article_type":"newspic","image_info":{"image_list":[{"image_media_id":"i"}]}}`},
	} {
		path := writeFile(t, home, "invalid.json", tc.payload)
		r := runCLI(home, nil, append(tc.args, path, "--dry-run", "--dangerous")...)
		if e := decodeEnvelope(t, r.Stdout); e.Error == nil || e.Error.Code != "E_VALIDATION" || strings.Contains(r.Stdout+r.Stderr, "DO_NOT_PRINT") {
			t.Errorf("unsafe or accepted input for %v", tc.args)
		}
	}
}

func TestDraftInvalidRequests(t *testing.T) {
	home := t.TempDir()
	invalid := writeFile(t, home, "bad.json", `[{"title":"bad","content":"c","thumb_media_id":"i","cover_info":{"crop_percent_list":[{"ratio":"16_9","x1":"0","x2":"1","y1":"0","y2":"1"}]}}]`)
	item := `{"title":"test","content":"text","thumb_media_id":"cover"}`
	nine := writeFile(t, home, "nine.json", "["+strings.Repeat(item+",", 8)+item+"]")
	for _, args := range [][]string{
		{"draft", "update", "--index", "8", "--media-id", "D", "--article-file", invalid},
		{"draft", "create", "--articles-file", nine},
		{"draft", "product-card", "--product-id", "1", "--article-type", "news", "--card-type", "3"},
		{"draft", "product-card", "--product-id", "1", "--article-type", "newspic", "--card-type", "0"},
		{"draft", "create", "--articles-file", invalid},
		{"draft", "create", "--articles-file", invalid, "--title", "conflict"},
	} {
		r := runCLI(home, nil, append(args, "--dangerous", "--dry-run")...)
		if e := decodeEnvelope(t, r.Stdout); e.Error == nil || e.Error.Code != "E_VALIDATION" {
			t.Fatalf("%v: %s", args, r.Stdout)
		}
	}
}
