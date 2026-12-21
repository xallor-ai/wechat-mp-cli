package e2e

func init() {
	boundaryCases = append(boundaryCases, []boundaryCase{
		{name: "message autoreply", write: false, args: []string{"message", "autoreply"}},
		{name: "message custom send", write: true, flag: "json-file", file: `request.json:{"touser":"USER","msgtype":"text","text":{"content":"hello"}}`, args: []string{"message", "custom", "send", "--dangerous"}},
		{name: "message custom typing", write: true, args: []string{"message", "custom", "typing", "--touser", "OPENID", "--command", "Typing", "--dangerous"}},
		{name: "customer list", write: false, args: []string{"customer", "list"}},
		{name: "customer online", write: false, args: []string{"customer", "online"}},
		{name: "customer add", write: true, args: []string{"customer", "add", "--kf-account", "agent@example", "--nickname", "Agent", "--dangerous"}},
		{name: "customer update", write: true, args: []string{"customer", "update", "--kf-account", "agent@example", "--nickname", "Agent", "--dangerous"}},
		{name: "customer delete", write: true, args: []string{"customer", "delete", "--kf-account", "agent@example", "--dangerous"}},
		{name: "customer invite", write: true, args: []string{"customer", "invite", "--kf-account", "agent@example", "--invite-wx", "agent", "--dangerous"}},
		{name: "customer avatar", write: true, png: "avatar", args: []string{"customer", "avatar", "--kf-account", "agent@example", "--dangerous"}},
		{name: "customer session create", write: true, args: []string{"customer", "session", "create", "--kf-account", "agent@example", "--openid", "OPENID", "--dangerous"}},
		{name: "customer session close", write: true, args: []string{"customer", "session", "close", "--kf-account", "agent@example", "--openid", "OPENID", "--dangerous"}},
		{name: "customer session get", write: false, args: []string{"customer", "session", "get", "--openid", "OPENID"}},
		{name: "customer session list", write: false, args: []string{"customer", "session", "list", "--kf-account", "agent@example"}},
		{name: "customer session waiting", write: false, args: []string{"customer", "session", "waiting"}},
	}...)
}
