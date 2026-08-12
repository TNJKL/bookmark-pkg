package ratelimit

import "context"

func (r *redisRepo) GetCurrentRateLimit(ctx context.Context, key string) (int, error) {
	if r == nil || r.client == nil {
		return 0, nil
	}
	return r.client.Get(ctx, key).Int()
}
