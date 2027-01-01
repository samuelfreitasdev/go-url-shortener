package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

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
