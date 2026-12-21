package mpapi

import (
	"strings"
	"testing"
)

func TestPreparedLimits(t *testing.T) {
	a := Article{Title: strings.Repeat("图", 32), Author: strings.Repeat("名", 16), Digest: strings.Repeat("摘", 120), Content: "X", ThumbMediaID: "C"}
	if err := a.ValidatePrepared(); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*Article){
		func(b *Article) { b.Title += "字" }, func(b *Article) { b.Author += "字" }, func(b *Article) { b.Digest += "字" },
		func(b *Article) { b.Content = strings.Repeat("文", 20000) }, func(b *Article) { b.ContentSourceURL = strings.Repeat("a", 1025) },
		func(b *Article) { b.PicCrop11 = "1_0_0_1" },
	} {
		b := a
		change(&b)
		if b.ValidatePrepared() == nil {
			t.Fatal("invalid article accepted")
		}
	}
}
