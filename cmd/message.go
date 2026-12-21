package cmd

import (
	"fmt"
	"strings"

	"github.com/fatecannotbealtered/wechat-mp-cli/internal/mpapi"
	"github.com/spf13/cobra"
)

// massSendOpenIDCap is the WeChat /cgi-bin/message/mass/send per-call limit. The
// list is delivered as one mass job (not chunked) — beyond the cap is a usage
// error, not a silent split, because a mass broadcast is a single async job.
const massSendOpenIDCap = 10000

var messageCmd = &cobra.Command{
	Use:   "message",
	Short: "Send and inspect mass (broadcast) messages",
}

var messageMassCmd = &cobra.Command{
	Use:   "mass",
	Short: "Mass-send broadcasts to tags, all followers, or an openid list",
}

// Images use a list for broadcasts but a single media_id for preview.
type massBody struct {
	text, mpnewsMediaID, voiceID, videoID, cardID, musicID string
	images                                                 []string
}

func resolveMassMessage(b massBody, preview bool) (map[string]any, string, error) {
	var body map[string]any
	var typ string
	count := 0
	set := func(kind, key string, content any) {
		count++
		typ = kind
		body = map[string]any{"msgtype": kind, key: content}
	}
	for _, entry := range []struct{ kind, field, value string }{
		{"text", "content", b.text}, {"mpnews", "media_id", b.mpnewsMediaID}, {"voice", "media_id", b.voiceID},
		{"mpvideo", "media_id", b.videoID}, {"wxcard", "card_id", b.cardID}, {"music", "media_id", b.musicID},
	} {
		if entry.value == "" {
			continue
		}
		value := strings.TrimSpace(entry.value)
		if value == "" {
			return nil, "", fmt.Errorf("empty %s message value", entry.kind)
		}
		if entry.kind == "music" && !preview {
			return nil, "", fmt.Errorf("music is only supported for preview")
		}
		set(entry.kind, entry.kind, map[string]string{entry.field: value})
	}
	if len(b.images) > 0 {
		ids := make([]string, len(b.images))
		for i, id := range b.images {
			ids[i] = strings.TrimSpace(id)
			if ids[i] == "" {
				return nil, "", fmt.Errorf("--image-media-id cannot be empty")
			}
		}
		if preview {
			if len(ids) != 1 {
				return nil, "", fmt.Errorf("image previews take exactly one --image-media-id")
			}
			set("image", "image", map[string]string{"media_id": ids[0]})
		} else {
			set("image", "images", map[string][]string{"media_ids": ids})
		}
	}
	if count != 1 {
		return nil, "", fmt.Errorf("select exactly one message body; see command help")
	}
	return body, typ, nil
}

var massSendAll = struct {
	account string
	tagID   int
	toAll   bool
	body    massBody
}{}

// resolveSendAllFilter builds the audience filter for a mass sendall. The
// audience must be exactly one of the two mutually exclusive choices: every
// follower (--to-all) or a single tag (--tag-id). Giving both is a contract
// violation, not a precedence question — otherwise --to-all would silently win
// and a tag-scoped broadcast could fan out to the whole base by accident.
func resolveSendAllFilter(toAll bool, tagID int) (map[string]any, error) {
	switch {
	case toAll && tagID > 0:
		return nil, fmt.Errorf("--to-all and --tag-id are mutually exclusive: set exactly one")
	case toAll:
		return map[string]any{"is_to_all": true}, nil
	case tagID > 0:
		return map[string]any{"is_to_all": false, "tag_id": tagID}, nil
	default:
		return nil, fmt.Errorf("set --to-all or a positive --tag-id")
	}
}

var massSendAllCmd = writeCommand(&cobra.Command{
	Use:   "sendall",
	Short: "Broadcast to all followers or a single tag (asynchronous)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		body, msgType, err := resolveMassMessage(massSendAll.body, false)
		if err != nil {
			return fail(ExitBadArgs, "E_VALIDATION", err.Error(), false)
		}
		filter, err := resolveSendAllFilter(massSendAll.toAll, massSendAll.tagID)
		if err != nil {
			return fail(ExitBadArgs, "E_VALIDATION", err.Error(), false)
		}
		payload := map[string]any{"filter": filter}
		for k, v := range body {
			payload[k] = v
		}
		audience := fmt.Sprintf("tag_id=%d", massSendAll.tagID)
		if massSendAll.toAll {
			audience = "all followers"
		}
		return withOfficialClient(massSendAll.account, "message.mass.sendall", map[string]any{"request": payload,
			"audience":      audience,
			"msgtype":       msgType,
			"will_call_api": true,
			"api_operation": "message/mass/sendall",
			"note":          "Mass send is asynchronous and reaches real followers; poll with message mass get --msg-id.",
		}, func(client *mpapi.Client, token, alias string) error {
			res, err := client.MassSendAll(apiCtx(), token, payload)
			if err != nil {
				return handleError(err)
			}
			res["account"] = alias
			res["audience"] = audience
			res["status_hint"] = "run message mass get --msg-id <msg_id>"
			return printData(res)
		})
	},
}, "critical", "Broadcasts a message to all followers or a tag of the Official Account.")

var massSend = struct {
	account string
	openids []string
	body    massBody
}{}

var massSendCmd = writeCommand(&cobra.Command{
	Use:   "send",
	Short: "Broadcast to an explicit openid list (≤10000, one async job)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Plural input: comma-separated and/or repeated, de-duped, order preserved.
		openids := parsePluralFlag(massSend.openids)
		if err := requireTargets(openids, "--openids", massSendOpenIDCap); err != nil {
			return fail(ExitBadArgs, "E_VALIDATION", err.Error(), false)
		}
		if len(openids) < 2 {
			return fail(ExitBadArgs, "E_VALIDATION", "--openids requires at least two distinct recipients; use preview for one", false)
		}
		body, msgType, err := resolveMassMessage(massSend.body, false)
		if err != nil {
			return fail(ExitBadArgs, "E_VALIDATION", err.Error(), false)
		}
		payload := map[string]any{"touser": openids}
		for k, v := range body {
			payload[k] = v
		}
		return withOfficialClient(massSend.account, "message.mass.send", map[string]any{"request": payload,
			"action":        "mass_send",
			"total":         len(openids),
			"targets":       openids,
			"msgtype":       msgType,
			"will_call_api": true,
			"api_operation": "message/mass/send",
			"note":          "One asynchronous mass job for the whole openid list; not atomic per recipient. Poll with message mass get --msg-id.",
		}, func(client *mpapi.Client, token, alias string) error {
			res, err := client.MassSend(apiCtx(), token, payload)
			if err != nil {
				return handleError(err)
			}
			res["account"] = alias
			res["total"] = len(openids)
			res["status_hint"] = "run message mass get --msg-id <msg_id>"
			return printData(res)
		})
	},
}, "critical", "Broadcasts a message to an explicit list of up to 10000 followers.")

var massPreview = struct {
	account  string
	openid   string
	towxname string
	body     massBody
}{}

var massPreviewCmd = writeCommand(&cobra.Command{
	Use:   "preview",
	Short: "Send a single preview of a mass message to one recipient",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		openid := strings.TrimSpace(massPreview.openid)
		towxname := strings.TrimSpace(massPreview.towxname)
		if (openid == "") == (towxname == "") {
			return fail(ExitBadArgs, "E_VALIDATION", "set --openid or --towxname for the preview recipient", false)
		}
		body, msgType, err := resolveMassMessage(massPreview.body, true)
		if err != nil {
			return fail(ExitBadArgs, "E_VALIDATION", err.Error(), false)
		}
		payload := map[string]any{}
		if openid != "" {
			payload["touser"] = openid
		}
		if towxname != "" {
			payload["towxname"] = towxname
		}
		for k, v := range body {
			payload[k] = v
		}
		return withOfficialClient(massPreview.account, "message.mass.preview", map[string]any{"request": payload,
			"recipient":     strings.TrimSpace(openid + towxname),
			"msgtype":       msgType,
			"will_call_api": true,
			"api_operation": "message/mass/preview",
			"note":          "Sends one real message to the preview recipient only.",
		}, func(client *mpapi.Client, token, alias string) error {
			res, err := client.MassPreview(apiCtx(), token, payload)
			if err != nil {
				return handleError(err)
			}
			res["account"] = alias
			return printData(res)
		})
	},
}, "high", "Sends one preview copy of a mass message to a single recipient.")

var massGet = struct {
	account string
	msgID   int64
}{}

var massGetCmd = readCommand(&cobra.Command{
	Use:   "get",
	Short: "Read the delivery status of a mass-send job",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requirePositiveInt64(massGet.msgID, "--msg-id"); err != nil {
			return fail(ExitBadArgs, "E_VALIDATION", err.Error(), false)
		}
		cfg, account, token, err := accessToken(massGet.account)
		if err != nil {
			return fail(ExitBadArgs, "E_CONFIG", err.Error(), false)
		}
		client, err := apiClient(cfg)
		if err != nil {
			return handleError(err)
		}
		res, err := client.MassGet(apiCtx(), token, massGet.msgID)
		if err != nil {
			return handleError(err)
		}
		res["account"] = account.Alias
		return printData(res)
	},
}, "mass_status")

var massDelete = struct {
	account    string
	msgID      int64
	articleIdx int
}{}

var massDeleteCmd = writeCommand(&cobra.Command{
	Use:   "delete",
	Short: "Delete (recall) a sent mass message",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requirePositiveInt64(massDelete.msgID, "--msg-id"); err != nil {
			return fail(ExitBadArgs, "E_VALIDATION", err.Error(), false)
		}
		payload := map[string]any{"account": massDelete.account, "msg_id": massDelete.msgID, "article_idx": massDelete.articleIdx}
		ok, err := confirmWrite("message.mass.delete", payload, map[string]any{
			"msg_id":        massDelete.msgID,
			"article_idx":   massDelete.articleIdx,
			"will_call_api": true,
			"api_operation": "message/mass/delete",
			"note":          "Recalls a sent mass message; only the article content is removed, delivery already happened.",
		})
		if err != nil || !ok {
			return err
		}
		cfg, account, token, err := accessToken(massDelete.account)
		if err != nil {
			return fail(ExitBadArgs, "E_CONFIG", err.Error(), false)
		}
		client, err := apiClient(cfg)
		if err != nil {
			return handleError(err)
		}
		res, err := client.MassDelete(apiCtx(), token, massDelete.msgID, massDelete.articleIdx)
		if err != nil {
			return handleError(err)
		}
		res["account"] = account.Alias
		res["msg_id"] = massDelete.msgID
		return printData(res)
	},
}, "critical", "Recalls a sent mass message from the Official Account.")

func init() {
	bindMassBody(massSendAllCmd, &massSendAll.body)
	massSendAllCmd.Flags().StringVar(&massSendAll.account, "account", "", "Account alias; defaults to configured default")
	massSendAllCmd.Flags().IntVar(&massSendAll.tagID, "tag-id", 0, "Send to followers carrying this tag id")
	massSendAllCmd.Flags().BoolVar(&massSendAll.toAll, "to-all", false, "Send to all followers instead of a tag")

	bindMassBody(massSendCmd, &massSend.body)
	massSendCmd.Flags().StringVar(&massSend.account, "account", "", "Account alias; defaults to configured default")
	massSendCmd.Flags().StringArrayVar(&massSend.openids, "openids", nil, "Recipient openids: comma-separated and/or repeated (≤10000, one job)")

	bindMassBody(massPreviewCmd, &massPreview.body)
	massPreviewCmd.Flags().StringVar(&massPreview.account, "account", "", "Account alias; defaults to configured default")
	massPreviewCmd.Flags().StringVar(&massPreview.openid, "openid", "", "Preview recipient openid")
	massPreviewCmd.Flags().StringVar(&massPreview.towxname, "towxname", "", "Preview recipient WeChat id (alternative to --openid)")

	massGetCmd.Flags().StringVar(&massGet.account, "account", "", "Account alias; defaults to configured default")
	massGetCmd.Flags().Int64Var(&massGet.msgID, "msg-id", 0, "Mass message msg_id returned by sendall/send")

	massDeleteCmd.Flags().StringVar(&massDelete.account, "account", "", "Account alias; defaults to configured default")
	massDeleteCmd.Flags().Int64Var(&massDelete.msgID, "msg-id", 0, "Mass message msg_id to recall")
	massDeleteCmd.Flags().IntVar(&massDelete.articleIdx, "article-idx", 0, "Article index inside an mpnews set (0 = first)")

	messageMassCmd.AddCommand(massSendAllCmd, massSendCmd, massPreviewCmd, massGetCmd, massDeleteCmd)
	messageCmd.AddCommand(messageMassCmd)
	rootCmd.AddCommand(messageCmd)
}

func bindMassBody(cmd *cobra.Command, b *massBody) {
	flags := cmd.Flags()
	flags.StringVar(&b.voiceID, "voice-media-id", "", "Voice material ID")
	flags.StringVar(&b.videoID, "video-media-id", "", "Video ID prepared for WeChat mass messaging")
	flags.StringVar(&b.cardID, "card-id", "", "WeChat card ID")
	flags.StringArrayVar(&b.images, "image-media-id", nil, "Image material ID; repeat for broadcasts, specify once for preview")
	if cmd.Name() == "preview" {
		flags.StringVar(&b.musicID, "music-media-id", "", "Music media ID (preview only)")
	}

	cmd.Flags().StringVar(&b.mpnewsMediaID, "mpnews-media-id", "", "Published-article media_id to broadcast (mpnews)")
	cmd.Flags().StringVar(&b.text, "text", "", "Plain-text content to broadcast")
}
