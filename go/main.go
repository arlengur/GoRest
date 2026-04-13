package main

import (
	api "bitbucket.org/gotest/go/property_api"
	"github.com/gin-gonic/gin"
)

func main() {
	//Create Gin router
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// Instantiate the properties Handler and provide it with a memory store
	store := api.NewMemStore()
	propertiesHandler := api.NewPropertiesHandler(store)

	// Register routes for the API
	router.GET("/", propertiesHandler.Health)
	router.GET("/properties", propertiesHandler.ListProperties)
	router.GET("/properties/minPrice/:price", propertiesHandler.FilterMinPrice)
	router.GET("/properties/maxPrice/:price", propertiesHandler.FilterMaxPrice)
	router.GET("/properties/minRoi/:roi", propertiesHandler.FilterMinRoi)
	router.GET("/properties/location/:location", propertiesHandler.FilterLocation)
	router.GET("/properties/ascPrice", propertiesHandler.SortPriceAsc)
	router.GET("/properties/descPrice", propertiesHandler.SortPriceDesc)
	router.GET("/properties/descRoi", propertiesHandler.SortRoiDesc)
	router.GET("/properties/:id", propertiesHandler.GetProperty)

	// Start the server on port 8080
	router.Run()
}
