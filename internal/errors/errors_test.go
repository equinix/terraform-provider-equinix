package errors

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/equinix/rest-go"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/packethost/packngo"
	"github.com/stretchr/testify/assert"
)

func TestProvider_HasApplicationErrorCode(t *testing.T) {
	// given
	code := "ERR-505"
	errors := []rest.ApplicationError{
		{
			Code: "ERR-505",
		},
		{
			Code: acctest.RandString(10),
		},
	}
	// when
	result := HasApplicationErrorCode(errors, code)
	// then
	assert.True(t, result, "Error list contains error with given code")
}

func TestProvider_IsRestNotFoundError(t *testing.T) {
	// given
	input := []error{
		rest.Error{HTTPCode: http.StatusNotFound, Message: "Not Found"},
		rest.Error{HTTPCode: http.StatusInternalServerError, Message: "Internal Server Error"},
		fmt.Errorf("some bogus error"),
	}
	expected := []bool{
		true,
		false,
		false,
	}
	// when
	result := make([]bool, len(input))
	for i := range input {
		result[i] = IsRestNotFoundError(input[i])
	}
	// then
	assert.Equal(t, expected, result, "Result matches expected output")
}

func TestFriendlyError(t *testing.T) {
	tests := []struct {
		name       string
		err        *packngo.ErrorResponse
		statusCode int
		isAPIError bool
		expected   string
	}{
		{
			name:     "nil response with errors",
			err:      &packngo.ErrorResponse{Errors: []string{"canceled"}},
			expected: "canceled",
		},
		{
			name:     "nil response with single error",
			err:      &packngo.ErrorResponse{SingleError: "canceled"},
			expected: "canceled",
		},
		{
			name: "non-nil response",
			err: &packngo.ErrorResponse{
				Response: &http.Response{
					StatusCode: http.StatusNotFound,
					Header: http.Header{
						"Content-Type": {"application/json"},
						"X-Request-Id": {"request-id"},
					},
				},
				Errors: []string{"not found"},
			},
			statusCode: http.StatusNotFound,
			isAPIError: true,
			expected:   "API Error HTTP 404 not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var friendly *ErrorResponse
			assert.NotPanics(t, func() {
				var ok bool
				friendly, ok = FriendlyError(tt.err).(*ErrorResponse)
				assert.True(t, ok)
			})
			if assert.NotNil(t, friendly) {
				assert.Equal(t, tt.statusCode, friendly.StatusCode)
				assert.Equal(t, tt.isAPIError, friendly.IsAPIError)
				assert.Equal(t, tt.expected, friendly.Error())
			}
		})
	}
}
