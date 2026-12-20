package mpapi

import (
	"fmt"
	"strconv"
	"strings"
)

type CoverInfo struct {
	Crops []Crop `json:"crop_percent_list"`
}

type Crop struct {
	Ratio string `json:"ratio"`
	X1    string `json:"x1"`
	Y1    string `json:"y1"`
	X2    string `json:"x2"`
	Y2    string `json:"y2"`
}

type ProductInfo struct {
	Footer struct {
		ProductKey string `json:"product_key"`
	} `json:"footer_product_info"`
}

// ValidatePrepared checks the complete, already-uploaded article format.
func (a Article) ValidatePrepared() error {
	if strings.TrimSpace(a.Title) == "" {
		return fmt.Errorf("title is required")
	}
	switch a.ArticleType {
	case "", "news":
		if strings.TrimSpace(a.Content) == "" || strings.TrimSpace(a.ThumbMediaID) == "" || a.ImageInfo != nil {
			return fmt.Errorf("news requires content and thumb_media_id, not image_info")
		}
	case "newspic":
		if strings.TrimSpace(a.Content) == "" {
			return fmt.Errorf("newspic requires content")
		}
		if a.ImageInfo == nil || len(a.ImageInfo.ImageList) < 1 || len(a.ImageInfo.ImageList) > 20 {
			return fmt.Errorf("newspic requires 1-20 images")
		}
		for _, im := range a.ImageInfo.ImageList {
			if strings.TrimSpace(im.ImageMediaID) == "" {
				return fmt.Errorf("image_media_id is required")
			}
		}
	default:
		return fmt.Errorf("article_type must be news or newspic")
	}
	for _, flag := range []*int{a.NeedOpenComment, a.OnlyFansCanComment} {
		if flag != nil && *flag != 0 && *flag != 1 {
			return fmt.Errorf("comment flags must be 0 or 1")
		}
	}
	if a.ProductInfo != nil && strings.TrimSpace(a.ProductInfo.Footer.ProductKey) == "" {
		return fmt.Errorf("footer_product_info.product_key is required")
	}
	if a.CoverInfo == nil {
		return nil
	}
	if len(a.CoverInfo.Crops) == 0 {
		return fmt.Errorf("crop_percent_list must not be empty")
	}
	seen := map[string]bool{}
	for _, c := range a.CoverInfo.Crops {
		if seen[c.Ratio] || !(c.Ratio == "2.35_1" || c.Ratio == "1_1" || (c.Ratio == "16_9" && a.ArticleType == "newspic")) {
			return fmt.Errorf("unsupported or duplicate crop ratio")
		}
		seen[c.Ratio] = true
		x1, e1 := strconv.ParseFloat(c.X1, 64)
		x2, e2 := strconv.ParseFloat(c.X2, 64)
		y1, e3 := strconv.ParseFloat(c.Y1, 64)
		y2, e4 := strconv.ParseFloat(c.Y2, 64)
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil || !(0 <= x1 && x1 < x2 && x2 <= 1 && 0 <= y1 && y1 < y2 && y2 <= 1) {
			return fmt.Errorf("crop must be a positive rectangle within [0,1]")
		}
	}
	return nil
}
