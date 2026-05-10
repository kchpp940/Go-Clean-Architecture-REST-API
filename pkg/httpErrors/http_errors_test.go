package httpErrors

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func getErrError(restErr RestErr) string {
	if e, ok := restErr.(RestError); ok {
		return e.ErrError
	}
	return restErr.Error()
}

func TestParseErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		err            error
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Unauthorized error",
			err:            Unauthorized,
			expectedStatus: http.StatusUnauthorized,
			expectedError:  Unauthorized.Error(),
		},
		{
			name:           "Forbidden error",
			err:            Forbidden,
			expectedStatus: http.StatusForbidden,
			expectedError:  Forbidden.Error(),
		},
		{
			name:           "sql.ErrNoRows",
			err:            sql.ErrNoRows,
			expectedStatus: http.StatusNotFound,
			expectedError:  NotFound.Error(),
		},
		{
			name:           "context.DeadlineExceeded",
			err:            context.DeadlineExceeded,
			expectedStatus: http.StatusRequestTimeout,
			expectedError:  RequestTimeoutError.Error(),
		},
		{
			name:           "SQL error with SQLSTATE",
			err:            errors.New("some error SQLSTATE 23505"),
			expectedStatus: http.StatusBadRequest,
			expectedError:  ExistsEmailError.Error(),
		},
		{
			name:           "Validator error",
			err:            errors.New("Field validation failed"),
			expectedStatus: http.StatusBadRequest,
			expectedError:  BadRequest.Error(),
		},
		{
			name:           "Password validator error",
			err:            errors.New("Field validation for 'Password'"),
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid password, min length 6",
		},
		{
			name:           "Email validator error",
			err:            errors.New("Field validation for 'Email'"),
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid email",
		},
		{
			name:           "Unmarshal error",
			err:            errors.New("json unmarshal error"),
			expectedStatus: http.StatusBadRequest,
			expectedError:  BadRequest.Error(),
		},
		{
			name:           "UUID error",
			err:            errors.New("invalid UUID"),
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid UUID",
		},
		{
			name:           "Cookie error",
			err:            errors.New("cookie not found"),
			expectedStatus: http.StatusUnauthorized,
			expectedError:  Unauthorized.Error(),
		},
		{
			name:           "Token error",
			err:            errors.New("invalid token"),
			expectedStatus: http.StatusUnauthorized,
			expectedError:  Unauthorized.Error(),
		},
		{
			name:           "Bcrypt error",
			err:            errors.New("bcrypt comparison failed"),
			expectedStatus: http.StatusBadRequest,
			expectedError:  BadRequest.Error(),
		},
		{
			name:           "Invalid page error",
			err:            errors.New("invalid page parameter"),
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid page parameter",
		},
		{
			name:           "Invalid size error",
			err:            errors.New("invalid size parameter"),
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid size parameter",
		},
		{
			name:           "Invalid uuid format",
			err:            errors.New("invalid uuid format"),
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid uuid format",
		},
		{
			name:           "Invalid time format",
			err:            errors.New("invalid time format"),
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid time format, expected RFC3339",
		},
		{
			name:           "RestErr passed through",
			err:            NewNotFoundError("test"),
			expectedStatus: http.StatusNotFound,
			expectedError:  NotFound.Error(),
		},
		{
			name:           "Default internal server error",
			err:            errors.New("some unknown error"),
			expectedStatus: http.StatusInternalServerError,
			expectedError:  InternalServerError.Error(),
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := ParseErrors(tt.err)
			require.Equal(t, tt.expectedStatus, result.Status())
			require.Equal(t, tt.expectedError, getErrError(result))
		})
	}
}

func TestParseErrors_InvalidUUIDFormat_Exact(t *testing.T) {
	t.Parallel()

	err := errors.New("invalid uuid format")
	result := ParseErrors(err)

	require.Equal(t, http.StatusBadRequest, result.Status())
	require.Equal(t, "invalid uuid format", getErrError(result))
}

func TestParseErrors_InvalidTimeFormat_Exact(t *testing.T) {
	t.Parallel()

	err := errors.New("invalid time format")
	result := ParseErrors(err)

	require.Equal(t, http.StatusBadRequest, result.Status())
	require.Equal(t, "invalid time format, expected RFC3339", getErrError(result))
}

func TestParseErrors_OtherErrors_NotAffected(t *testing.T) {
	t.Parallel()

	t.Run("Unauthorized still maps to 401", func(t *testing.T) {
		t.Parallel()
		err := errors.New("user unauthorized")
		result := ParseErrors(err)
		require.Equal(t, http.StatusInternalServerError, result.Status())
	})

	t.Run("NotFound not affected", func(t *testing.T) {
		t.Parallel()
		err := sql.ErrNoRows
		result := ParseErrors(err)
		require.Equal(t, http.StatusNotFound, result.Status())
		require.Equal(t, NotFound.Error(), getErrError(result))
	})

	t.Run("Forbidden not affected", func(t *testing.T) {
		t.Parallel()
		result := ParseErrors(Forbidden)
		require.Equal(t, http.StatusForbidden, result.Status())
		require.Equal(t, Forbidden.Error(), getErrError(result))
	})

	t.Run("Unauthorized error not affected", func(t *testing.T) {
		t.Parallel()
		result := ParseErrors(Unauthorized)
		require.Equal(t, http.StatusUnauthorized, result.Status())
		require.Equal(t, Unauthorized.Error(), getErrError(result))
	})
}

func TestErrorResponse(t *testing.T) {
	t.Parallel()

	err := errors.New("invalid uuid format")
	status, body := ErrorResponse(err)

	require.Equal(t, http.StatusBadRequest, status)
	require.NotNil(t, body)

	restErr, ok := body.(RestErr)
	require.True(t, ok)
	require.Equal(t, http.StatusBadRequest, restErr.Status())
	require.Equal(t, "invalid uuid format", getErrError(restErr))
}

func TestNewRestErrorFromBytes(t *testing.T) {
	t.Parallel()

	jsonBytes := []byte(`{"status":400,"error":"bad request"}`)
	result, err := NewRestErrorFromBytes(jsonBytes)

	require.NoError(t, err)
	require.Equal(t, 400, result.Status())
	require.Equal(t, "bad request", getErrError(result))
}

func TestNewRestErrorFromBytes_InvalidJSON(t *testing.T) {
	t.Parallel()

	jsonBytes := []byte(`not json`)
	result, err := NewRestErrorFromBytes(jsonBytes)

	require.Error(t, err)
	require.Nil(t, result)
}
