package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samuelfreitasdev/go-url-shortener/store"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestRedirectUnknownCodeReturns404(t *testing.T) {
	store.InitializeStore()
	r := gin.New()
	r.GET("/:shortUrl", RedirectUrl)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/does-not-exist", nil))

	assert.Equal(t, http.StatusNotFound, w.Code)
}
