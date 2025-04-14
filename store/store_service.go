package store

import (
	"context"
	"fmt"
	"github.com/go-redis/redis/v8"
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

func InitializeStore() *StoreService {
	redisClient := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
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

func SaveUrl(shortUrl string, original string) {
	err := storeService.redisClient.Set(ctx, shortUrl, original, CacheDuration).Err()
	if err != nil {
		panic(fmt.Sprintf("Failed to save url: %s", err))
	}
}

func GetUrl(shortUrl string) string {
	result, err := storeService.redisClient.Get(ctx, shortUrl).Result()
	if err != nil {
		panic(fmt.Sprintf("Failed to get url: %s", err))
	}
	return result
}
