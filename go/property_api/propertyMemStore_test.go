package property_api

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

var m = MemStore{
	list: []Property{
		{Id: 1, Title: "ETH/USD", PriceUSD: 2055.33, PriceETH: 2055.50, Location: "location", Roi: 9.09, FundedPercent: 0.01, Status: "active"},
		{Id: 2, Title: "ETH/USD", PriceUSD: 2055.33, PriceETH: 2075.50, Location: "location", Roi: 10.09, FundedPercent: 0.01, Status: "active"},
		{Id: 3, Title: "ETH/USD", PriceUSD: 2055.33, PriceETH: 2065.50, Location: "location", Roi: 9.09, FundedPercent: 0.01, Status: "active"},
	},
}

func TestMain(m *testing.M) {
	code := m.Run()

	os.Exit(code)
}

func TestFiltering(t *testing.T) {
	t.Run("Test MinPrice for 2055", func(t *testing.T) {
		props := m.MinPrice(2055)

		assert.Len(t, props, 3)
	})

	t.Run("Test MinPrice for 2076", func(t *testing.T) {
		props := m.MinPrice(2076)

		assert.Len(t, props, 0)
	})

	t.Run("Test MaxPrice for 2055", func(t *testing.T) {
		props := m.MaxPrice(2055)

		assert.Len(t, props, 0)
	})

	t.Run("Test MaxPrice for 2076", func(t *testing.T) {
		props := m.MaxPrice(2076)

		assert.Len(t, props, 3)
	})

	t.Run("Test MinRoi for 9", func(t *testing.T) {
		props := m.MinRoi(9)

		assert.Len(t, props, 3)
	})

	t.Run("Test MinRoi for 10", func(t *testing.T) {
		props := m.MinRoi(11)

		assert.Len(t, props, 0)
	})

	t.Run("Test Location filter for location", func(t *testing.T) {
		props := m.ByLocation("loc")

		assert.Len(t, props, 3)
	})

	t.Run("Test Location filter for loc", func(t *testing.T) {
		props := m.ByLocation("la")

		assert.Len(t, props, 0)
	})
}

func TestSorting(t *testing.T) {
	t.Run("Test PriceAsc", func(t *testing.T) {
		props := m.PriceAsc()

		var result []int64
		for _, v := range props {
			result = append(result, v.Id)
		}

		assert.EqualValues(t, result, []int64{1, 3, 2})
	})

	t.Run("Test PriceDesc", func(t *testing.T) {
		props := m.PriceDesc()

		var result []int64
		for _, v := range props {
			result = append(result, v.Id)
		}

		assert.EqualValues(t, result, []int64{2, 3, 1})
	})

	t.Run("Test RoiDesc", func(t *testing.T) {
		props := m.RoiDesc()

		var result []int64
		for _, v := range props {
			result = append(result, v.Id)
		}

		assert.EqualValues(t, result, []int64{2, 1, 3})
	})
}
