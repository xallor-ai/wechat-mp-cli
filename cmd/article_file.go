package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/fatecannotbealtered/wechat-mp-cli/internal/mpapi"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func runArticleFile(cmd *cobra.Command, alias string, update bool) error {
	flag, operation := "articles-file", "draft.create"
	if update {
		flag, operation = "article-file", "draft.update"
		if draftUpdate.index < 0 {
			return fail(ExitBadArgs, "E_VALIDATION", "--index must be nonnegative", false)
		}
	}
	var conflict string
	cmd.LocalNonPersistentFlags().Visit(func(f *pflag.Flag) {
		if f.Name != flag && f.Name != "account" && f.Name != "media-id" && f.Name != "index" {
			conflict = f.Name
		}
	})
	if conflict != "" {
		return fail(ExitBadArgs, "E_VALIDATION", "cannot combine --"+flag+" with --"+conflict, false)
	}
	path, _ := cmd.Flags().GetString(flag)
	raw, err := os.ReadFile(path)
	if err != nil {
		return fail(ExitBadArgs, "E_VALIDATION", err.Error(), false)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var articles []mpapi.Article
	if update {
		articles = make([]mpapi.Article, 1)
		err = dec.Decode(&articles[0])
	} else {
		err = dec.Decode(&articles)
	}
	if err != nil || len(articles) == 0 || dec.Decode(new(any)) != io.EOF {
		return fail(ExitBadArgs, "E_VALIDATION", "expected a nonempty article array for create or one article object for update, with known fields", false)
	}
	titles := make([]string, len(articles))
	for i, a := range articles {
		if err := a.ValidatePrepared(); err != nil {
			return fail(ExitBadArgs, "E_VALIDATION", fmt.Sprintf("article %d: %v", i, err), false)
		}
		titles[i] = a.Title
	}
	preview := map[string]any{"titles": titles, "file": path, "content_hash": sha256Hex(string(raw))}
	if update {
		preview["media_id"] = draftUpdate.mediaID
		preview["index"] = draftUpdate.index
	}
	return withOfficialClient(alias, operation, preview, func(client *mpapi.Client, token, account string) error {
		if update {
			res, err := client.UpdateDraft(apiCtx(), token, draftUpdate.mediaID, draftUpdate.index, articles[0])
			if err != nil {
				return handleError(err)
			}
			res["account"], res["media_id"], res["index"], res["images"] = account, draftUpdate.mediaID, draftUpdate.index, []string{}
			return printData(res)
		}
		res, err := client.AddDraft(apiCtx(), token, mpapi.DraftAddRequest{Articles: articles})
		if err != nil {
			return handleError(err)
		}
		return printData(map[string]any{"account": account, "app_id": preview["app_id"], "media_id": res.MediaID, "title": titles[0], "images": []string{}})
	})
}

// Bind writes to a resolved target before any network request, including token refresh.
func withOfficialClient(alias, operation string, preview map[string]any, run func(*mpapi.Client, string, string) error) error {
	cfg, target, err := resolveAccount(alias)
	if err != nil {
		return fail(ExitBadArgs, "E_CONFIG", err.Error(), false)
	}
	if operation != "" {
		preview["account"], preview["app_id"] = target.Alias, target.AppID
		ok, err := confirmWrite(operation, map[string]any{"api_base": cfg.APIBase, "preview": preview}, preview)
		if !ok || err != nil {
			return err
		}
	}
	current, account, token, err := accessToken(target.Alias)
	if err != nil {
		return fail(ExitBadArgs, "E_CONFIG", err.Error(), false)
	}
	if current.APIBase != cfg.APIBase || account.AppID != target.AppID {
		return fail(ExitConflict, "E_CONFLICT", "account changed; retry from preview", false)
	}
	client, err := apiClient(current)
	if err != nil {
		return handleError(err)
	}
	return run(client, token, account.Alias)
}
