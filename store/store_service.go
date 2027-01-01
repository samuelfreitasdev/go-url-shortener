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

func SaveUrl(shortUrl string, original string) error {
	err := storeService.redisClient.Set(ctx, shortUrl, original, CacheDuration).Err()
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
