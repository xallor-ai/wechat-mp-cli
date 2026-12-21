package e2e

func init() {
	boundaryCases = append(boundaryCases, []boundaryCase{
		{name: "message template send", write: true, flag: "json-file", file: `request.json:{"touser":"USER","template_id":"T","data":{"thing1":{"value":"test"}}}`, args: []string{"message", "template", "send", "--dangerous"}},
		{name: "message template subscribe", write: true, flag: "json-file", file: `request.json:{"touser":"USER","template_id":"T","scene":"1","title":"test","data":{"content":{"value":"test"}}}`, args: []string{"message", "template", "subscribe", "--dangerous"}},
		{name: "message template list", write: false, args: []string{"message", "template", "list"}},
		{name: "message template add", write: true, flag: "json-file", file: `request.json:{"template_id_short":"123","keyword_name_list":["time"]}`, args: []string{"message", "template", "add", "--dangerous"}},
		{name: "message template delete", write: true, args: []string{"message", "template", "delete", "--template-id", "TEMPLATE", "--dangerous"}},
		{name: "message template industry-get", write: false, args: []string{"message", "template", "industry-get"}},
		{name: "message template industry-set", write: true, args: []string{"message", "template", "industry-set", "--industry-id1", "1", "--industry-id2", "2", "--dangerous"}},
		{name: "message subscription send", write: true, flag: "json-file", file: `request.json:{"touser":"USER","template_id":"T","data":{"thing1":{"value":"test"}},"lang":"zh_CN","miniprogram_state":"formal"}`, args: []string{"message", "subscription", "send", "--dangerous"}},
		{name: "message subscription list", write: false, args: []string{"message", "subscription", "list"}},
		{name: "message subscription categories", write: false, args: []string{"message", "subscription", "categories"}},
		{name: "message subscription titles", write: false, args: []string{"message", "subscription", "titles", "--ids", "1", "--start", "0", "--limit", "10"}},
		{name: "message subscription keywords", write: false, args: []string{"message", "subscription", "keywords", "--tid", "100"}},
		{name: "message subscription add", write: true, flag: "json-file", file: `request.json:{"tid":"123","kidList":[1,2],"sceneDesc":"test"}`, args: []string{"message", "subscription", "add", "--dangerous"}},
		{name: "message subscription delete", write: true, args: []string{"message", "subscription", "delete", "--template-id", "TEMPLATE", "--dangerous"}},
	}...)
}
