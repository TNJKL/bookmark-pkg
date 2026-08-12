package requestutils

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

func TestGetUserIDFromRequest(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		setupCtx    func() *gin.Context
		expectedUID string
		expectedErr error
	}{
		{
			name: "happy path - valid user ID in claims",
			setupCtx: func() *gin.Context {
				rec := httptest.NewRecorder()
				ctx, _ := gin.CreateTestContext(rec)
				ctx.Set("claims", jwt.MapClaims{"sub": "user-123"})
				return ctx
			},
			expectedUID: "user-123",
			expectedErr: nil,
		},
		{
			name: "error case - missing claims in context",
			setupCtx: func() *gin.Context {
				rec := httptest.NewRecorder()
				ctx, _ := gin.CreateTestContext(rec)
				return ctx
			},
			expectedUID: "",
			expectedErr: ErrNoClaims,
		},
		{
			name: "error case - invalid claims type",
			setupCtx: func() *gin.Context {
				rec := httptest.NewRecorder()
				ctx, _ := gin.CreateTestContext(rec)
				ctx.Set("claims", "not-a-map-claim")
				return ctx
			},
			expectedUID: "",
			expectedErr: ErrNoClaims,
		},
		{
			name: "error case - claims missing sub field",
			setupCtx: func() *gin.Context {
				rec := httptest.NewRecorder()
				ctx, _ := gin.CreateTestContext(rec)
				ctx.Set("claims", jwt.MapClaims{"email": "user@test.com"})
				return ctx
			},
			expectedUID: "",
			expectedErr: ErrNoClaims,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := tc.setupCtx()
			uid, err := GetUserIDFromRequest(ctx)
			assert.Equal(t, tc.expectedUID, uid)
			assert.Equal(t, tc.expectedErr, err)
		})
	}
}
