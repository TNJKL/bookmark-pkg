package requestutils

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

type dummyInput struct {
	Name string `json:"name" validate:"required"`
}

func TestBindInputFromRequest(t *testing.T) {
	t.Parallel()

	t.Run("valid POST JSON body", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(rec)
		ctx.Request = httptest.NewRequest(http.MethodPost, "/test", bytes.NewBufferString(`{"name":"Kakarot"}`))
		ctx.Request.Header.Set("Content-Type", "application/json")

		res, err := BindInputFromRequest[dummyInput](ctx)
		assert.NoError(t, err)
		assert.Equal(t, "Kakarot", res.Name)
	})

	t.Run("invalid POST JSON body - missing required field", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(rec)
		ctx.Request = httptest.NewRequest(http.MethodPost, "/test", bytes.NewBufferString(`{}`))
		ctx.Request.Header.Set("Content-Type", "application/json")

		res, err := BindInputFromRequest[dummyInput](ctx)
		assert.Error(t, err)
		assert.Nil(t, res)
	})

	t.Run("BindInputFromRequestWithAuth success", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(rec)
		ctx.Set("claims", jwt.MapClaims{"sub": "user-456"})
		ctx.Request = httptest.NewRequest(http.MethodPost, "/test", bytes.NewBufferString(`{"name":"Vegeta"}`))
		ctx.Request.Header.Set("Content-Type", "application/json")

		input, uid, err := BindInputFromRequestWithAuth[dummyInput](ctx)
		assert.NoError(t, err)
		assert.Equal(t, "user-456", uid)
		assert.Equal(t, "Vegeta", input.Name)
	})
}
