package store

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

var testStoreService = &StoreService{}

func init() {
	testStoreService = InitializeStore()
}

func TestStoreInit(t *testing.T) {
	assert.True(t, testStoreService.redisClient != nil, "Redis client should not be nil")
}

func TestInsertiongAndRetrievingUrl(t *testing.T) {
	originalUrl := "https://www.example.com"
	shortUrl := "Zdas123"

	assert.NoError(t, SaveUrl(shortUrl, originalUrl))
	retrievedUrl, err := GetUrl(shortUrl)
	assert.NoError(t, err)

	assert.Equal(t, originalUrl, retrievedUrl, "Retrieved URL should match the original URL")
}
