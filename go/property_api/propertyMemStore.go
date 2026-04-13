package property_api

import (
	"errors"
	"slices"
	"sort"
	"strings"

	"bitbucket.org/gotest/go/utils"
)

var (
	ErrNotFound = errors.New("not found")
)

type MemStore struct {
	list []Property
}

func NewMemStore() *MemStore {
	list := []Property{
		{Id: 1, Title: "ETH/USD", PriceUSD: 2055.33, PriceETH: 2055.50, Location: "location", Roi: 9.09, FundedPercent: 0.01, Status: "active"},
		{Id: 2, Title: "ETH/USD", PriceUSD: 2055.33, PriceETH: 2075.50, Location: "location", Roi: 10.09, FundedPercent: 0.01, Status: "active"},
		{Id: 3, Title: "ETH/USD", PriceUSD: 2055.33, PriceETH: 2065.50, Location: "location", Roi: 9.09, FundedPercent: 0.01, Status: "active"},
	}

	return &MemStore{
		list,
	}
}

func (m MemStore) List() []Property {
	return m.list
}

func (m MemStore) Get(id int64) (Property, error) {
	found := slices.IndexFunc(m.list, func(p Property) bool { return p.Id == id })
	if found != -1 {
		return m.list[found], nil
	} else {
		return Property{}, ErrNotFound
	}
}

func (m MemStore) MinPrice(price float64) []Property {
	return utils.Filter(m.list, func(p Property) bool { return p.PriceETH >= price })
}

func (m MemStore) MaxPrice(price float64) []Property {
	return utils.Filter(m.list, func(p Property) bool { return p.PriceETH <= price })
}

func (m MemStore) MinRoi(price float64) []Property {
	return utils.Filter(m.list, func(p Property) bool { return p.Roi >= price })
}

func (m MemStore) ByLocation(location string) []Property {
	return utils.Filter(m.list, func(p Property) bool { return strings.Contains(p.Location, location) })
}

func (m MemStore) PriceAsc() []Property {
	copy := append([]Property{}, m.list...)

	sort.Slice(copy, func(i, j int) bool {
		return copy[i].PriceETH < copy[j].PriceETH
	})
	return copy
}

func (m MemStore) PriceDesc() []Property {
	copy := append([]Property{}, m.list...)

	sort.Slice(copy, func(i, j int) bool {
		return copy[i].PriceETH > copy[j].PriceETH
	})
	return copy
}

func (m MemStore) RoiDesc() []Property {
	copy := append([]Property{}, m.list...)

	sort.Slice(copy, func(i, j int) bool {
		return copy[i].Roi > copy[j].Roi
	})
	return copy
}
