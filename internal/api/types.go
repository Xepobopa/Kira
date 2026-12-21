package api

// Product uses the food database's field names without a UUID or persistence.
// Unknown nutrition stays nil: callers must not treat it as a measured zero.
// All nutrients are per 100 g as reported by the provider, never per serving.
type Product struct {
	Title          string   `json:"title"`
	Barcode        *string  `json:"barcode"`
	Source         string   `json:"source"`
	KcalPer100g    *float64 `json:"kcal_per_100g"`
	ProteinPer100g *float64 `json:"protein_per_100g"`
	FatPer100g     *float64 `json:"fat_per_100g"`
	CarbsPer100g   *float64 `json:"carbs_per_100g"`
}

type SearchResult struct {
	Products     []Product `json:"products"`
	Page         int       `json:"page"`
	PageSize     int       `json:"page_size"`
	PageCount    int       `json:"page_count"`
	Count        int       `json:"count"`
	IsCountExact bool      `json:"is_count_exact"`
	TimedOut     bool      `json:"timed_out"`
}
