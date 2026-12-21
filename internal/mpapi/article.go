package mpapi

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

type CoverInfo struct {
	Crops []Crop `json:"crop_percent_list"`
}

type Crop struct {
	Ratio string `json:"ratio"`
	X1    string `json:"x1,omitempty"`
	Y1    string `json:"y1,omitempty"`
	X2    string `json:"x2,omitempty"`
	Y2    string `json:"y2,omitempty"`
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
	if utf8.RuneCountInString(a.Title) > 32 || utf8.RuneCountInString(a.Author) > 16 || utf8.RuneCountInString(a.Digest) > 120 {
		return fmt.Errorf("title, author and digest limits are 32, 16 and 120 characters")
	}
	if len(a.ContentSourceURL) > 1024 || len(a.Content) >= 1<<20 || utf8.RuneCountInString(a.Content) >= 20000 {
		return fmt.Errorf("article content or source URL exceeds WeChat limits")
	}
	for _, value := range []string{a.PicCrop2351, a.PicCrop11} {
		if value == "" {
			continue
		}
		parts := strings.Split(value, "_")
		if a.ArticleType == "newspic" || len(parts) != 4 || !validRectangle(parts[0], parts[1], parts[2], parts[3]) {
			return fmt.Errorf("legacy pic_crop requires news and x1_y1_x2_y2 coordinates")
		}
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
		coords := []string{c.X1, c.Y1, c.X2, c.Y2}
		present := 0
		for _, value := range coords {
			if value != "" {
				present++
			}
		}
		if present != 0 && present != len(coords) {
			return fmt.Errorf("crop coordinates must be all present or all omitted")
		}
		if present == len(coords) && !validRectangle(c.X1, c.Y1, c.X2, c.Y2) {
			return fmt.Errorf("crop must be a positive rectangle within [0,1]")
		}
	}
	return nil
}
func validRectangle(left, top, right, bottom string) bool {
	x1, e1 := strconv.ParseFloat(left, 64)
	x2, e2 := strconv.ParseFloat(right, 64)
	y1, e3 := strconv.ParseFloat(top, 64)
	y2, e4 := strconv.ParseFloat(bottom, 64)
	return e1 == nil && e2 == nil && e3 == nil && e4 == nil && 0 <= x1 && x1 < x2 && x2 <= 1 && 0 <= y1 && y1 < y2 && y2 <= 1
}
