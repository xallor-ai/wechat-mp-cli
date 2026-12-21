package e2e

func init() {
	boundaryCases = append(boundaryCases, []boundaryCase{
		{name: "draft product-card", write: false, args: []string{"draft", "product-card", "--product-id", "1000000", "--article-type", "news", "--card-type", "2"}},
	}...)
}
