package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSaveUrlReturnsError(t *testing.T) {
	service := InitializeStore()
	assert.NoError(t, service.Ping(context.Background()))
	assert.NoError(t, service.Close())

	assert.Error(t, service.Ping(context.Background()))
	assert.Error(t, service.SaveUrl("abc", "https://www.example.com"))
}
