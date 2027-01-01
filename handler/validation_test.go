package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samuelfreitasdev/go-url-shortener/store"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestCreateShortUrlValidation(t *testing.T) {
	store.InitializeStore()
	r := gin.New()
	r.POST("/", CreateShortUrl)

	cases := map[string]int{
		"https://www.example.com/path?q=1": http.StatusOK,
		"HTTP://example.com":               http.StatusOK,
		"javascript:alert(1)":              http.StatusBadRequest,
		"ftp://example.com":                http.StatusBadRequest,
		"any text":                         http.StatusBadRequest,
		"www.example.com":                  http.StatusBadRequest,
		"/relative":                        http.StatusBadRequest,
		"https:example.com":                http.StatusBadRequest,
		"http://:80":                       http.StatusBadRequest,
	}
	for url, status := range cases {
		w := httptest.NewRecorder()
		body := strings.NewReader(`{"url": "` + url + `"}`)
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/", body))

		assert.Equal(t, status, w.Code, url)
	}
}
