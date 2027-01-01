package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/samuelfreitasdev/go-url-shortener/store"
	"github.com/stretchr/testify/assert"
)

func TestCreateShortUrlKeepsBothUrlsOnCollision(t *testing.T) {
	service := store.InitializeStore()
	t.Cleanup(func() { _ = service.Close() })
	r := gin.New()
	r.POST("/", CreateShortUrl)
	r.GET("/:shortUrl", RedirectUrl)

	// Both URLs hash to the same code.
	urls := []string{"https://example.com/5254813", "https://example.com/6301795"}
	var codes []string
	for _, original := range urls {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"url":"`+original+`"}`)))
		var body map[string]string
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		codes = append(codes, path.Base(body["short_url"]))
	}

	assert.NotEqual(t, codes[0], codes[1])
	for i, code := range codes {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/"+code, nil))
		assert.Equal(t, urls[i], w.Header().Get("Location"))
	}
}

func TestCreateShortUrlRejectsLargeInput(t *testing.T) {
	r := gin.New()
	r.POST("/", CreateShortUrl)

	for size, status := range map[int]int{
		3_000:  http.StatusBadRequest,
		20_000: http.StatusRequestEntityTooLarge,
	} {
		body := `{"url":"https://example.com/` + strings.Repeat("a", size) + `"}`
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
		assert.Equal(t, status, w.Code)
	}
}
