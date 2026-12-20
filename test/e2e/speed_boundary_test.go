package e2e

func init() {
	boundaryCases = append(boundaryCases, []boundaryCase{
		{name: "message mass speed-get", write: false, args: []string{"message", "mass", "speed-get"}},
		{name: "message mass speed-set", write: true, args: []string{"message", "mass", "speed-set", "--speed", "1", "--dangerous"}},
	}...)
}
