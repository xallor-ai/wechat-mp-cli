package mpapi

func init() {
	Operations = append(Operations, []Operation{
		{"user remark", "POST", "/cgi-bin/user/info/updateremark", "openid remark", "Change a follower remark", true},
		{"user blacklist list", "POST", "/cgi-bin/tags/members/getblacklist", "begin_openid?", "List blocked followers", false},
		{"user blacklist add", "POST", "/cgi-bin/tags/members/batchblacklist", "openid_list", "Block up to 20 followers", true},
		{"user blacklist remove", "POST", "/cgi-bin/tags/members/batchunblacklist", "openid_list", "Unblock up to 20 followers", true},
		{"user tags", "POST", "/cgi-bin/tags/getidlist", "openid", "Read follower tag IDs", false},
	}...)
}
