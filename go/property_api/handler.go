package property_api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PropertiesHandler struct {
	store PropertyStore
}

func NewPropertiesHandler(s PropertyStore) *PropertiesHandler {
	return &PropertiesHandler{
		store: s,
	}
}

func (h PropertiesHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

func (h PropertiesHandler) ListProperties(c *gin.Context) {
	c.JSON(200, h.store.List())
}

func (h PropertiesHandler) GetProperty(c *gin.Context) {
	idStr := c.Param("id")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	property, err := h.store.Get(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, property)
}

func (h PropertiesHandler) FilterMinPrice(c *gin.Context) {
	priceStr := c.Param("price")

	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, h.store.MinPrice(price))

}

func (h PropertiesHandler) FilterMaxPrice(c *gin.Context) {
	priceStr := c.Param("price")

	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, h.store.MaxPrice(price))
}

func (h PropertiesHandler) FilterMinRoi(c *gin.Context) {
	priceStr := c.Param("roi")

	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, h.store.MinRoi(price))
}

func (h PropertiesHandler) FilterLocation(c *gin.Context) {
	location := c.Param("location")

	c.JSON(200, h.store.ByLocation(location))
}

func (h PropertiesHandler) SortPriceAsc(c *gin.Context) {
	props := h.store.PriceAsc()

	c.JSON(200, props)
}

func (h PropertiesHandler) SortPriceDesc(c *gin.Context) {
	props := h.store.PriceDesc()

	c.JSON(200, props)
}

func (h PropertiesHandler) SortRoiDesc(c *gin.Context) {
	props := h.store.RoiDesc()

	c.JSON(200, props)
}
