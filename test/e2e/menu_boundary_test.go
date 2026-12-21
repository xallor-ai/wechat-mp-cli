package e2e

func init() {
	boundaryCases = append(boundaryCases, []boundaryCase{
		{name: "menu legacy-get", write: false, args: []string{"menu", "legacy-get"}},
		{name: "menu delconditional", write: true, args: []string{"menu", "delconditional", "--menuid", "100", "--dangerous"}},
		{name: "menu trymatch", write: false, args: []string{"menu", "trymatch", "--user-id", "OPENID"}},
	}...)
}
