package store

import (
	"context"
	"errors"
	"fmt"
	"github.com/go-redis/redis/v8"
	"os"
	"time"
)

type StoreService struct {
	redisClient *redis.Client
}

var (
	storeService = &StoreService{}
	ctx          = context.Background()
)

const CacheDuration = 6 * time.Hour

func redisAddr() string {
	if addr := os.Getenv("REDIS_ADDR"); addr != "" {
		return addr
	}
	return "localhost:6379"
}

func InitializeStore() *StoreService {
	redisClient := redis.NewClient(&redis.Options{
		Addr:     redisAddr(),
		Password: "", // no password set
		DB:       0,  // use default DB
	})

	pong, err := redisClient.Ping(ctx).Result()
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to redis: %s", err))
	}

	fmt.Println("Redis connection established:", pong)
	storeService.redisClient = redisClient
	return storeService
}

// ErrCodeTaken is returned when a short code already points to another URL.
var ErrCodeTaken = errors.New("short code already in use")

// SaveUrl stores the URL under the code, or renews its expiry if it is already there.
func SaveUrl(shortUrl string, original string) error {
	// NX with GET writes only when the key is free and otherwise returns its current value.
	current, err := storeService.redisClient.SetArgs(ctx, shortUrl, original,
		redis.SetArgs{Mode: "NX", Get: true, TTL: CacheDuration}).Result()
	switch {
	case errors.Is(err, redis.Nil):
		return nil
	case err != nil:
	case current != original:
		return ErrCodeTaken
	default:
		err = storeService.redisClient.Expire(ctx, shortUrl, CacheDuration).Err()
	}
	if err != nil {
		return fmt.Errorf("failed to save url: %w", err)
	}
	return nil
}

// ErrNotFound is returned when a short code does not exist or has expired.
var ErrNotFound = errors.New("short url not found")

func GetUrl(shortUrl string) (string, error) {
	result, err := storeService.redisClient.Get(ctx, shortUrl).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("failed to get url: %w", err)
	}
	return result, nil
}

// Ping reports whether Redis is reachable.
func Ping(ctx context.Context) error {
	return storeService.redisClient.Ping(ctx).Err()
}

// Close releases the Redis connections.
func (s *StoreService) Close() error {
	return s.redisClient.Close()
}
