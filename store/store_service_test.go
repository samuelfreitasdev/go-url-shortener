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

	assert.NoError(t, testStoreService.SaveUrl(shortUrl, originalUrl))
	retrievedUrl, err := testStoreService.GetUrl(shortUrl)
	assert.NoError(t, err)

	assert.Equal(t, originalUrl, retrievedUrl, "Retrieved URL should match the original URL")
}

func TestSaveUrlKeepsTheFirstUrlOfACode(t *testing.T) {
	const code, original = "taken123", "https://www.example.com/first"

	assert.NoError(t, testStoreService.SaveUrl(code, original))
	assert.NoError(t, testStoreService.SaveUrl(code, original))
	assert.ErrorIs(t, testStoreService.SaveUrl(code, "https://www.example.com/second"), ErrCodeTaken)

	kept, err := testStoreService.GetUrl(code)
	assert.NoError(t, err)
	assert.Equal(t, original, kept)
}
