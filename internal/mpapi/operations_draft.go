package mpapi

func init() {
	Operations = append(Operations, []Operation{
		{"draft product-card", "POST", "/channels/ec/service/product/getcardinfo", "product_id article_type card_type", "Get a product key or card DOM", false},
	}...)
}
