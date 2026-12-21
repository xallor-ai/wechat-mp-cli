package mpapi

func init() {
	Operations = append(Operations, []Operation{
		{"message autoreply", "GET", "/cgi-bin/get_current_autoreply_info", "", "Read auto-reply rules", false},
		{"message custom send", "POST", "/cgi-bin/message/custom/send", "@touser msgtype", "Send a customer service message", true},
		{"message custom typing", "POST", "/cgi-bin/message/custom/typing", "touser command", "Set or cancel typing", true},
		{"customer list", "GET", "/cgi-bin/customservice/getkflist", "", "List customer service accounts", false},
		{"customer online", "GET", "/cgi-bin/customservice/getonlinekflist", "", "List online agents", false},
		{"customer add", "POST", "/customservice/kfaccount/add", "kf_account nickname", "Add a customer service account", true},
		{"customer update", "POST", "/customservice/kfaccount/update", "kf_account nickname", "Rename a customer service account", true},
		{"customer delete", "POST", "/customservice/kfaccount/del", "kf_account", "Delete a customer service account", true},
		{"customer invite", "POST", "/customservice/kfaccount/inviteworker", "kf_account invite_wx", "Invite a customer service agent", true},
		{"customer avatar", "POST", "/customservice/kfaccount/uploadheadimg", "kf_account avatar", "Upload an agent avatar", true},
		{"customer session create", "POST", "/customservice/kfsession/create", "kf_account openid", "Assign a customer conversation", true},
		{"customer session close", "POST", "/customservice/kfsession/close", "kf_account openid", "Close a customer conversation", true},
		{"customer session get", "GET", "/customservice/kfsession/getsession", "openid", "Read customer session", false},
		{"customer session list", "GET", "/customservice/kfsession/getsessionlist", "kf_account", "List agent conversations", false},
		{"customer session waiting", "GET", "/customservice/kfsession/getwaitcase", "", "List waiting customers", false},
	}...)
}
