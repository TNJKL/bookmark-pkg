package ratelimit

import (
	"context"
	"time"
)

//go:generate mockery --name Repo --filename repo.go
type Repo interface {
	IncreaseRateLimit(ctx context.Context, key string, exp time.Duration)
	GetCurrentRateLimit(ctx context.Context, key string) (int, error)
}
