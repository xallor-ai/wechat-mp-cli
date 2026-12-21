package mpapi

func init() {
	Operations = append(Operations, []Operation{
		{"message template send", "POST", "/cgi-bin/message/template/send", "@touser template_id data", "Send a service template message", true},
		{"message template subscribe", "POST", "/cgi-bin/message/template/subscribe", "@touser template_id scene title data", "Send a one-time subscription message", true},
		{"message template list", "GET", "/cgi-bin/template/get_all_private_template", "", "List private templates", false},
		{"message template add", "POST", "/cgi-bin/template/api_add_template", "@template_id_short keyword_name_list", "Add a private template", true},
		{"message template delete", "POST", "/cgi-bin/template/del_private_template", "template_id", "Delete a private template", true},
		{"message template industry-get", "GET", "/cgi-bin/template/get_industry", "", "Read template industries", false},
		{"message template industry-set", "POST", "/cgi-bin/template/api_set_industry", "industry_id1 industry_id2", "Set template industries", true},
		{"message subscription send", "POST", "/cgi-bin/message/subscribe/bizsend", "@touser template_id data", "Send a service-account subscription notification (requires permission)", true},
		{"message subscription list", "GET", "/wxaapi/newtmpl/gettemplate", "", "List subscription templates", false},
		{"message subscription categories", "GET", "/wxaapi/newtmpl/getcategory", "", "List subscription template categories", false},
		{"message subscription titles", "GET", "/wxaapi/newtmpl/getpubtemplatetitles", "ids start limit", "List public template titles", false},
		{"message subscription keywords", "GET", "/wxaapi/newtmpl/getpubtemplatekeywords", "tid", "Read public template keywords", false},
		{"message subscription add", "POST", "/wxaapi/newtmpl/addtemplate", "@tid kidList sceneDesc", "Add a subscription template", true},
		{"message subscription delete", "POST", "/wxaapi/newtmpl/deltemplate", "priTmplId", "Delete a subscription template", true},
	}...)
}
