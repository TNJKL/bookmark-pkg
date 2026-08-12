package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/TNJKL/bookmark-pkg/pkg/requestutils"
	"github.com/TNJKL/bookmark-pkg/ratelimit"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type RateLimit interface {
	RateLimit() gin.HandlerFunc
}

type rateLimitMiddleWare struct {
	repo ratelimit.Repo
}

func NewRateLimit(repo ratelimit.Repo) RateLimit {
	return &rateLimitMiddleWare{
		repo: repo,
	}
}

const (
	rateLimitInterval  = 10 * time.Second
	rateLimitCount     = 20
	rateLimitKeyFormat = "rate_limit:%s"
)

func (r *rateLimitMiddleWare) RateLimit() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		//get userID from request
		uid, err := requestutils.GetUserIDFromRequest(ctx)
		if err != nil {
			return
		}

		//create rate limit key
		rateLimitKey := fmt.Sprintf(rateLimitKeyFormat, uid)

		//get current rate limit
		currentRate, err := r.repo.GetCurrentRateLimit(ctx, rateLimitKey)
		if err != nil {
			log.Error().Err(err).Msg("failed to get current rate limit")
		}

		//check if rate limit exceeded
		if currentRate >= rateLimitCount {
			ctx.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"message": "rate limit exceeded",
			})
			return
		}

		//increase rate limit
		r.repo.IncreaseRateLimit(ctx, rateLimitKey, rateLimitInterval)

		ctx.Next()
	}
}
