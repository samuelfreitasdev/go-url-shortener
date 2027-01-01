package handler

import (
	"crypto/tls"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestShortUrlHasScheme(t *testing.T) {
	t.Setenv("BASE_URL", "")
	req := httptest.NewRequest("POST", "http://localhost:9808/", nil)
	assert.Equal(t, "http://localhost:9808/abc", shortUrl(req, "abc"))

	req.TLS = &tls.ConnectionState{}
	assert.Equal(t, "https://localhost:9808/abc", shortUrl(req, "abc"))

	t.Setenv("BASE_URL", "https://sho.rt/")
	assert.Equal(t, "https://sho.rt/abc", shortUrl(req, "abc"))
}
