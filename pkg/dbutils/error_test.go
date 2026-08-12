package dbutils

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestCatchDBError(t *testing.T) {
	t.Parallel()

	customErr := errors.New("some unhandled db error")

	testCases := []struct {
		name        string
		inputErr    error
		expectedErr error
	}{
		{
			name:        "nil error",
			inputErr:    nil,
			expectedErr: nil,
		},
		{
			name:        "gorm record not found",
			inputErr:    gorm.ErrRecordNotFound,
			expectedErr: ErrRecordNotFound,
		},
		{
			name:        "string record not found",
			inputErr:    errors.New("sql: record not found"),
			expectedErr: ErrRecordNotFound,
		},
		{
			name:        "postgres duplicate username",
			inputErr:    errors.New(`duplicate key value violates unique constraint "uni_users_username"`),
			expectedErr: ErrDuplicationUsername,
		},
		{
			name:        "sqlite duplicate username",
			inputErr:    errors.New(`UNIQUE constraint failed: users.username`),
			expectedErr: ErrDuplicationUsername,
		},
		{
			name:        "postgres duplicate email",
			inputErr:    errors.New(`duplicate key value violates unique constraint "uni_users_email"`),
			expectedErr: ErrDuplicationEmail,
		},
		{
			name:        "sqlite duplicate email",
			inputErr:    errors.New(`UNIQUE constraint failed: users.email`),
			expectedErr: ErrDuplicationEmail,
		},
		{
			name:        "generic unique constraint",
			inputErr:    errors.New(`duplicate key value violates unique constraint "uni_bookmarks_code"`),
			expectedErr: ErrUniqueConstraint,
		},
		{
			name:        "unmatched error returned as-is",
			inputErr:    customErr,
			expectedErr: customErr,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := CatchDBError(tc.inputErr)
			assert.Equal(t, tc.expectedErr, err)
		})
	}
}
