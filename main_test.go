package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestListenAddr(t *testing.T) {
	t.Setenv("PORT", "")
	assert.Equal(t, ":9808", listenAddr())

	t.Setenv("PORT", "8080")
	assert.Equal(t, ":8080", listenAddr())
}
