package property_api

type PropertyStore interface {
	Get(id int64) (Property, error)
	List() []Property
	MinPrice(price float64) []Property
	MaxPrice(price float64) []Property
	MinRoi(price float64) []Property
	ByLocation(location string) []Property
	PriceAsc() []Property
	PriceDesc() []Property
	RoiDesc() []Property
}
