package mpapi

func init() {
	Operations = append(Operations, []Operation{
		{"menu legacy-get", "GET", "/cgi-bin/menu/get", "", "Get custom and conditional menus", false},
		{"menu delconditional", "POST", "/cgi-bin/menu/delconditional", "menuid", "Delete a conditional menu", true},
		{"menu trymatch", "POST", "/cgi-bin/menu/trymatch", "user_id", "Test menu matching for a user", false},
	}...)
}
