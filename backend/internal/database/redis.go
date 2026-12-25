package database

import (
	"context"

	"github.com/redis/go-redis/v9"
)

func NewRedis(url string) (*redis.Client, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	return redis.NewClient(opts), nil
}

func PingRedis(ctx context.Context, r *redis.Client) error {
	return r.Ping(ctx).Err()
}
