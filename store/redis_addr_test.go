package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRedisAddr(t *testing.T) {
	t.Setenv("REDIS_ADDR", "")
	assert.Equal(t, "localhost:6379", redisAddr())

	t.Setenv("REDIS_ADDR", "redis.internal:6380")
	assert.Equal(t, "redis.internal:6380", redisAddr())
}
