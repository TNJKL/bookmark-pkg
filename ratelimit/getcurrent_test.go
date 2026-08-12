package ratelimit

import (
	"context"
	"testing"
	"time"

	redisPkg "github.com/TNJKL/bookmark-pkg/pkg/redis"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func TestRedisRepo_GetCurrentRateLimit(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name        string
		setupRepo   func(ctx context.Context) Repo
		expectedVal int
		expectedErr error
	}{
		{
			name: "happy path - key exists",
			setupRepo: func(ctx context.Context) Repo {
				mockRedis := redisPkg.InitMockRedis(t)
				_ = mockRedis.Set(ctx, "rate_limit:user123", 5, 1*time.Minute).Err()
				return NewRedisRepo(mockRedis)
			},
			expectedVal: 5,
			expectedErr: nil,
		},

		{
			name: "key not found",
			setupRepo: func(ctx context.Context) Repo {
				mockRedis := redisPkg.InitMockRedis(t)
				return NewRedisRepo(mockRedis)
			},
			expectedVal: 0,
			expectedErr: redis.Nil,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()

			repo := tc.setupRepo(ctx)
			val, err := repo.GetCurrentRateLimit(ctx, "rate_limit:user123")

			assert.Equal(t, tc.expectedVal, val)
			assert.Equal(t, tc.expectedErr, err)
		})
	}
}
