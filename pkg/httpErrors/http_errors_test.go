package httpErrors

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestParseErrors_Unauthorized(t *testing.T) {
	t.Parallel()

	restErr := ParseErrors(Unauthorized)
	require.NotNil(t, restErr)
	require.Equal(t, http.StatusUnauthorized, restErr.Status())
	require.Contains(t, restErr.Error(), "Unauthorized")
}

func TestParseErrors_Forbidden(t *testing.T) {
	t.Parallel()

	restErr := ParseErrors(Forbidden)
	require.NotNil(t, restErr)
	require.Equal(t, http.StatusForbidden, restErr.Status())
	require.Contains(t, restErr.Error(), "Forbidden")
}

func TestParseErrors_NotFound(t *testing.T) {
	t.Parallel()

	restErr := ParseErrors(sql.ErrNoRows)
	require.NotNil(t, restErr)
	require.Equal(t, http.StatusNotFound, restErr.Status())
	require.Contains(t, restErr.Error(), "Not Found")
}

func TestParseErrors_DeadlineExceeded(t *testing.T) {
	t.Parallel()

	restErr := ParseErrors(context.DeadlineExceeded)
	require.NotNil(t, restErr)
	require.Equal(t, http.StatusRequestTimeout, restErr.Status())
}

func TestParseErrors_Unmarshal(t *testing.T) {
	t.Parallel()

	var s string
	unmarshalErr := json.Unmarshal([]byte("not valid json"), &s)
	require.NotNil(t, unmarshalErr)

	wrappedErr := errors.Wrap(unmarshalErr, "testRepo.json.Unmarshal")
	restErr := ParseErrors(wrappedErr)
	require.NotNil(t, restErr)
	require.Equal(t, http.StatusBadRequest, restErr.Status())
}

func TestParseErrors_InvalidUUID(t *testing.T) {
	t.Parallel()

	err := errors.New("invalid UUID length: 5")
	restErr := ParseErrors(err)
	require.NotNil(t, restErr)
	require.Equal(t, http.StatusBadRequest, restErr.Status())
}

func TestParseErrors_Cookie(t *testing.T) {
	t.Parallel()

	err := errors.New("cookie not found")
	restErr := ParseErrors(err)
	require.NotNil(t, restErr)
	require.Equal(t, http.StatusUnauthorized, restErr.Status())
}

func TestParseErrors_Token(t *testing.T) {
	t.Parallel()

	err := errors.New("invalid JWT token")
	restErr := ParseErrors(err)
	require.NotNil(t, restErr)
	require.Equal(t, http.StatusUnauthorized, restErr.Status())
}

func TestParseErrors_ValidationPassword(t *testing.T) {
	t.Parallel()

	err := errors.New("Field validation for 'Password' failed")
	restErr := ParseErrors(err)
	require.NotNil(t, restErr)
	require.Equal(t, http.StatusBadRequest, restErr.Status())
}

func TestParseErrors_ValidationEmail(t *testing.T) {
	t.Parallel()

	err := errors.New("Field validation for 'Email' failed")
	restErr := ParseErrors(err)
	require.NotNil(t, restErr)
	require.Equal(t, http.StatusBadRequest, restErr.Status())
}

func TestParseErrors_InvalidPage(t *testing.T) {
	t.Parallel()

	err := errors.New("invalid page parameter")
	restErr := ParseErrors(err)
	require.NotNil(t, restErr)
	require.Equal(t, http.StatusBadRequest, restErr.Status())
}

func TestParseErrors_InvalidSize(t *testing.T) {
	t.Parallel()

	err := errors.New("invalid size parameter")
	restErr := ParseErrors(err)
	require.NotNil(t, restErr)
	require.Equal(t, http.StatusBadRequest, restErr.Status())
}

func TestParseErrors_SqlDuplicate(t *testing.T) {
	t.Parallel()

	err := errors.New("SQLSTATE 23505")
	restErr := ParseErrors(err)
	require.NotNil(t, restErr)
	require.Equal(t, http.StatusBadRequest, restErr.Status())
}

func TestParseErrors_SqlOther(t *testing.T) {
	t.Parallel()

	err := errors.New("SQLSTATE 42P01")
	restErr := ParseErrors(err)
	require.NotNil(t, restErr)
	require.Equal(t, http.StatusBadRequest, restErr.Status())
}

func TestParseErrors_RestErrPassthrough(t *testing.T) {
	t.Parallel()

	originalErr := NewBadRequestError(errors.New("test"))
	restErr := ParseErrors(originalErr)
	require.NotNil(t, restErr)
	require.Equal(t, originalErr.Status(), restErr.Status())
	require.Equal(t, originalErr, restErr)
}

func TestParseErrors_InternalServerError(t *testing.T) {
	t.Parallel()

	err := errors.New("some unknown error")
	restErr := ParseErrors(err)
	require.NotNil(t, restErr)
	require.Equal(t, http.StatusInternalServerError, restErr.Status())
}

func TestErrorResponse(t *testing.T) {
	t.Parallel()

	status, restErr := ErrorResponse(Unauthorized)
	require.Equal(t, http.StatusUnauthorized, status)
	require.NotNil(t, restErr)
}
