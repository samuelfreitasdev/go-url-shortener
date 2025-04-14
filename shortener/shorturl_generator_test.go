package shortener

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestLinkGenerator(t *testing.T) {
	initialUrl1 := "https://www.example.com"
	shortUrl1 := GenerateShortLink(initialUrl1)

	assert.Equal(t, "cffgJto2", shortUrl1, "Retrieved URL should match the original URL")
}
