package e2e

func init() {
	boundaryCases = append(boundaryCases, []boundaryCase{
		{name: "user remark", write: true, args: []string{"user", "remark", "--openid", "OPENID", "--remark", "VIP", "--dangerous"}},
		{name: "user blacklist list", write: false, args: []string{"user", "blacklist", "list"}},
		{name: "user blacklist add", write: true, args: []string{"user", "blacklist", "add", "--openid-list", "OID1,OID2", "--dangerous"}},
		{name: "user blacklist remove", write: true, args: []string{"user", "blacklist", "remove", "--openid-list", "OID1,OID2", "--dangerous"}},
		{name: "user tags", write: false, args: []string{"user", "tags", "--openid", "OPENID"}},
	}...)
}
