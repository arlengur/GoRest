package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	api "bitbucket.org/gotest/go/property_api"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func readTestData(t *testing.T, name string) []byte {
	t.Helper()
	content, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Errorf("Could not read %v", name)
	}

	return content
}

func TestProperties(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.Default()

	// Create a MemStore and Property Handler
	store := api.NewMemStore()
	propertiesHandler := api.NewPropertiesHandler(store)

	// Testdata
	props := readTestData(t, "props.json")
	propsReader := bytes.NewReader(props)

	router.GET("/properties", propertiesHandler.ListProperties)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/properties", propsReader)
	router.ServeHTTP(w, req)

	res := w.Result()
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	assert.Equal(t, 200, w.Code)
	assert.JSONEq(t, string(props), string(data))
}

func TestPropertiesNotFound(t *testing.T) {
	router := gin.Default()

	// Create a MemStore and Property Handler
	store := api.NewMemStore()
	propertiesHandler := api.NewPropertiesHandler(store)

	// Testdata
	props := readTestData(t, "props.json")
	propsReader := bytes.NewReader(props)

	router.GET("/properties/:id", propertiesHandler.GetProperty)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/properties/4", propsReader)
	router.ServeHTTP(w, req)

	res := w.Result()
	defer res.Body.Close()

	assert.Equal(t, 404, w.Code)
}
