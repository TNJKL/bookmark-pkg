package ratelimit

import "github.com/redis/go-redis/v9"

type redisRepo struct {
	client *redis.Client
}

func NewRedisRepo(client *redis.Client) Repo {
	return &redisRepo{client: client}
}
