package database

import "github.com/redis/go-redis/v9"

// NewRedisClient initializes a Redis 7 client from a Redis URL.
func NewRedisClient(redisURL string) (*redis.Client, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}
	return redis.NewClient(opts), nil
}
