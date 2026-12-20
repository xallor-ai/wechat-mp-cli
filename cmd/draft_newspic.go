package cmd

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/fatecannotbealtered/wechat-mp-cli/internal/images"
	"github.com/fatecannotbealtered/wechat-mp-cli/internal/mpapi"
	"github.com/spf13/cobra"
)

type newspicOptions struct {
	account            string
	title              string
	author             string
	content            string
	contentFile        string
	images             []string
	imageMediaIDs      []string
	needOpenComment    int
	onlyFansCanComment int
}

var draftNewspic = newspicOptions{needOpenComment: -1, onlyFansCanComment: -1}

var draftNewspicCmd = writeCommand(&cobra.Command{
	Use:   "newspic",
	Short: "Create a WeChat image-post (newspic) draft",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		opts := draftNewspic
		title := strings.TrimSpace(opts.title)
		if err := required(title, "--title"); err != nil {
			return fail(ExitBadArgs, "E_VALIDATION", err.Error(), false)
		}
		content, source, err := resolveNewspicContent(opts.content, opts.contentFile)
		if err != nil {
			return fail(ExitBadArgs, "E_VALIDATION", err.Error(), false)
		}
		imagePaths := cleanStringList(opts.images, true)
		mediaIDs := cleanStringList(opts.imageMediaIDs, false)
		if len(imagePaths) == 0 && len(mediaIDs) == 0 {
			return fail(ExitBadArgs, "E_VALIDATION", "at least one --image or --image-media-id is required", false)
		}

		// Resolve the target and prepare every image before any remote writes.
		// Upload these same bytes after confirmation, without reopening the files.
		preparedImages := make([]*images.Prepared, len(imagePaths))
		hashes := make([]string, len(imagePaths))
		for i, path := range imagePaths {
			img, err := images.Prepare(path, "material")
			if err != nil {
				return fail(ExitBadArgs, "E_VALIDATION", fmt.Sprintf("cannot prepare %s: %v", path, err), false)
			}
			hashes[i] = fmt.Sprintf("%x", sha256.Sum256(img.Data))
			preparedImages[i] = img
		}
		targetCfg, target, err := resolveAccount(opts.account)
		if err != nil {
			return fail(ExitBadArgs, "E_CONFIG", err.Error(), false)
		}
		author := strings.TrimSpace(opts.author)
		preview := map[string]any{
			"account":               target.Alias,
			"app_id":                target.AppID,
			"title":                 title,
			"author":                author,
			"source":                source,
			"content_hash":          sha256Hex(content),
			"images":                imagePaths,
			"image_sha256":          hashes,
			"image_media_ids":       mediaIDs,
			"need_open_comment":     opts.needOpenComment,
			"only_fans_can_comment": opts.onlyFansCanComment,
			"article_type":          "newspic",
			"content_size":          len(content),
			"image_count":           len(imagePaths) + len(mediaIDs),
			"will_call_api":         true,
			"api_operation":         "draft/add",
		}
		payload := map[string]any{"preview": preview, "api_base": targetCfg.APIBase}
		ok, err := confirmWrite("draft.newspic", payload, preview)
		if err != nil || !ok {
			return err
		}

		cfg, account, token, err := accessToken(target.Alias)
		if err != nil {
			return fail(ExitBadArgs, "E_CONFIG", err.Error(), false)
		}
		if account.AppID != target.AppID || cfg.APIBase != targetCfg.APIBase {
			return fail(ExitConflict, "E_CONFLICT", "upload target changed; run --dry-run again", false)
		}
		client, err := apiClient(cfg)
		if err != nil {
			return handleError(err)
		}
		list := make([]mpapi.ImageInfoItem, 0, len(imagePaths)+len(mediaIDs))
		uploadedImages := make([]map[string]any, 0, len(imagePaths)+len(mediaIDs))
		for _, prepared := range preparedImages {
			upload, err := client.UploadImageBytes(apiCtx(), token, prepared.Data, prepared.Filename, prepared.ContentType, "material")
			if err != nil {
				return handleError(err)
			}
			if strings.TrimSpace(upload.MediaID) == "" {
				return handleError(errors.New("material image upload did not return media_id"))
			}
			list = append(list, mpapi.ImageInfoItem{ImageMediaID: upload.MediaID})
			uploadedImages = append(uploadedImages, map[string]any{
				"path":     prepared.Path,
				"media_id": upload.MediaID,
			})
		}
		for _, id := range mediaIDs {
			list = append(list, mpapi.ImageInfoItem{ImageMediaID: id})
			uploadedImages = append(uploadedImages, map[string]any{
				"media_id": id,
			})
		}
		article := mpapi.Article{
			ArticleType: "newspic",
			Title:       title,
			Author:      author,
			Content:     content,
			ImageInfo:   &mpapi.ImageInfo{ImageList: list},
		}
		if opts.needOpenComment >= 0 {
			article.NeedOpenComment = &opts.needOpenComment
		}
		if opts.onlyFansCanComment >= 0 {
			article.OnlyFansCanComment = &opts.onlyFansCanComment
		}
		res, err := client.AddDraft(apiCtx(), token, mpapi.DraftAddRequest{Articles: []mpapi.Article{article}})
		if err != nil {
			return handleError(err)
		}
		return printData(map[string]any{
			"account":         account.Alias,
			"media_id":        res.MediaID,
			"article_type":    "newspic",
			"title":           title,
			"uploaded_images": uploadedImages,
		})
	},
}, "high", "Creates a newspic image-post draft in the configured WeChat Official Account.")

func init() {
	draftNewspicCmd.Flags().StringVar(&draftNewspic.account, "account", "", "Account alias; defaults to configured default")
	draftNewspicCmd.Flags().StringVar(&draftNewspic.title, "title", "", "Image post title")
	draftNewspicCmd.Flags().StringVar(&draftNewspic.author, "author", "", "Image post author")
	draftNewspicCmd.Flags().StringVar(&draftNewspic.content, "content", "", "Raw HTML content")
	draftNewspicCmd.Flags().StringVar(&draftNewspic.contentFile, "content-file", "", "Plain or HTML content file")
	draftNewspicCmd.Flags().StringArrayVar(&draftNewspic.images, "image", nil, "Local image to upload as permanent material; repeatable")
	draftNewspicCmd.Flags().StringArrayVar(&draftNewspic.imageMediaIDs, "image-media-id", nil, "Existing permanent image media_id; repeatable, appended after --image")
	draftNewspicCmd.Flags().IntVar(&draftNewspic.needOpenComment, "need-open-comment", -1, "Comment setting: -1 omit, 0 closed, 1 open")
	draftNewspicCmd.Flags().IntVar(&draftNewspic.onlyFansCanComment, "only-fans-can-comment", -1, "Comment setting: -1 omit, 0 all users, 1 fans only")
	draftCmd.AddCommand(draftNewspicCmd)
}

func resolveNewspicContent(content, contentFile string) (string, string, error) {
	contentSet := strings.TrimSpace(content) != ""
	fileSet := strings.TrimSpace(contentFile) != ""
	if contentSet && fileSet {
		return "", "", errors.New("use only one of --content or --content-file")
	}
	if fileSet {
		data, err := os.ReadFile(contentFile)
		if err != nil {
			return "", "", err
		}
		return string(data), filepath.Clean(contentFile), nil
	}
	return content, "inline", nil
}

func cleanStringList(values []string, cleanPath bool) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if cleanPath {
			value = filepath.Clean(value)
		}
		out = append(out, value)
	}
	return out
}
