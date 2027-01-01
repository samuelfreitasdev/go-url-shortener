package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSaveUrlReturnsError(t *testing.T) {
	service := InitializeStore()
	assert.NoError(t, service.redisClient.Close())
	t.Cleanup(func() { InitializeStore() })

	assert.Error(t, SaveUrl("abc", "https://www.example.com"))
}
