package response

import (
	"errors"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
)

type sampleStruct struct {
	Username string `validate:"required"`
}

func TestInputFieldError(t *testing.T) {
	t.Parallel()

	val := validator.New()
	invalidObj := sampleStruct{Username: ""}
	validationErr := val.Struct(invalidObj)
	assert.Error(t, validationErr)

	testCases := []struct {
		name            string
		inputErr        error
		expectedMessage string
		hasDetails      bool
	}{
		{
			name:            "non-validation error returns InputErrResponse",
			inputErr:        errors.New("generic error"),
			expectedMessage: "Input error",
			hasDetails:      false,
		},
		{
			name:            "validation error returns detailed field errors",
			inputErr:        validationErr,
			expectedMessage: "Input error",
			hasDetails:      true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			msg := InputFieldError(tc.inputErr)
			assert.Equal(t, tc.expectedMessage, msg.Message)
			if tc.hasDetails {
				assert.NotEmpty(t, msg.Details)
			} else {
				assert.Nil(t, msg.Details)
			}
		})
	}
}
