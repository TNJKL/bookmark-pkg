package ratelimit

import (
	"context"
	"testing"
	"time"

	redisPkg "github.com/TNJKL/bookmark-pkg/pkg/redis"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func TestRedisRepo_IncreaseRateLimit(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		setupRepo  func() Repo
		verifyFunc func(ctx context.Context, client *redis.Client)
	}{
		{
			name: "happy path - increase rate limit and set TT",
			setupRepo: func() Repo {
				mockRedis := redisPkg.InitMockRedis(t)
				return NewRedisRepo(mockRedis)
			},
			verifyFunc: func(ctx context.Context, client *redis.Client) {
				val, err := client.Get(ctx, "rate_limit:user123").Int()
				assert.NoError(t, err)
				assert.Equal(t, 1, val)

				ttl, err := client.TTL(ctx, "rate_limit:user123").Result()
				assert.NoError(t, err)
				assert.True(t, ttl > 0)
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()

			var client *redis.Client
			repo := tc.setupRepo()
			if rRepo, ok := repo.(*redisRepo); ok {
				client = rRepo.client
			}
			repo.IncreaseRateLimit(ctx, "rate_limit:user123", 1*time.Minute)
			tc.verifyFunc(ctx, client)
		})
	}
}
