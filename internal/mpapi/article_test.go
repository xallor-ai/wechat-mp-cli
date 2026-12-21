package mpapi

import "testing"

func TestValidatePreparedDraftBoundaries(t *testing.T) {
	valid := Article{Title: "n", Content: "<p>x</p>", ThumbMediaID: "cover",
		PicCrop2351: "0_0_1_1", CoverInfo: &CoverInfo{Crops: []Crop{{Ratio: "1_1"}}}}
	if err := valid.ValidatePrepared(); err != nil {
		t.Fatal(err)
	}
	pic := Article{Title: "p", ArticleType: "newspic", Content: "caption",
		ImageInfo: &ImageInfo{ImageList: []ImageInfoItem{{ImageMediaID: "image"}}},
		CoverInfo: &CoverInfo{Crops: []Crop{{Ratio: "16_9"}}}}
	if err := pic.ValidatePrepared(); err != nil {
		t.Fatal(err)
	}
	if (Article{Title: "p", ArticleType: "newspic", ImageInfo: pic.ImageInfo}).ValidatePrepared() == nil {
		t.Fatal("missing content accepted")
	}
}
