package mpapi

func init() {
	Operations = append(Operations, []Operation{
		{"message mass speed-get", "POST", "/cgi-bin/message/mass/speed/get", "", "Read broadcast speed", false},
		{"message mass speed-set", "POST", "/cgi-bin/message/mass/speed/set", "speed", "Change broadcast speed", true},
	}...)
}
