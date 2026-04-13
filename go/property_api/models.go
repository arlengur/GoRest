package property_api

type Property struct {
	Id            int64   `json:"id"`
	Title         string  `json:"title"`
	PriceUSD      float64 `json:"priceUSD"`
	PriceETH      float64 `json:"priceETH"`
	Location      string  `json:"location"`
	Roi           float64 `json:"roi"`
	FundedPercent float64 `json:"fundedPercent"`
	Status        string  `json:"status"`
}
