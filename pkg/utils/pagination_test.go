package utils

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
)

func TestPaginationQuery_SetPage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		pageQuery   string
		expectedPage int
		expectErr   bool
	}{
		{
			name:        "empty page uses default",
			pageQuery:   "",
			expectedPage: minPage,
			expectErr:   false,
		},
		{
			name:        "valid page",
			pageQuery:   "5",
			expectedPage: 5,
			expectErr:   false,
		},
		{
			name:        "page 1",
			pageQuery:   "1",
			expectedPage: 1,
			expectErr:   false,
		},
		{
			name:        "invalid negative page",
			pageQuery:   "-1",
			expectedPage: 0,
			expectErr:   true,
		},
		{
			name:        "invalid zero page",
			pageQuery:   "0",
			expectedPage: 0,
			expectErr:   true,
		},
		{
			name:        "invalid non-numeric page",
			pageQuery:   "abc",
			expectedPage: 0,
			expectErr:   true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			q := &PaginationQuery{}
			err := q.SetPage(tt.pageQuery)
			if tt.expectErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.expectedPage, q.Page)
			}
		})
	}
}

func TestPaginationQuery_SetSize(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		sizeQuery   string
		expectedSize int
		expectErr   bool
	}{
		{
			name:        "empty size uses default",
			sizeQuery:   "",
			expectedSize: defaultSize,
			expectErr:   false,
		},
		{
			name:        "valid size",
			sizeQuery:   "20",
			expectedSize: 20,
			expectErr:   false,
		},
		{
			name:        "size 1",
			sizeQuery:   "1",
			expectedSize: 1,
			expectErr:   false,
		},
		{
			name:        "size at max is valid",
			sizeQuery:   "100",
			expectedSize: 100,
			expectErr:   false,
		},
		{
			name:        "size exceeds max is error",
			sizeQuery:   "200",
			expectedSize: 0,
			expectErr:   true,
		},
		{
			name:        "size exceeds max by 1 is error",
			sizeQuery:   "101",
			expectedSize: 0,
			expectErr:   true,
		},
		{
			name:        "invalid negative size",
			sizeQuery:   "-1",
			expectedSize: 0,
			expectErr:   true,
		},
		{
			name:        "invalid zero size",
			sizeQuery:   "0",
			expectedSize: 0,
			expectErr:   true,
		},
		{
			name:        "invalid non-numeric size",
			sizeQuery:   "abc",
			expectedSize: 0,
			expectErr:   true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			q := &PaginationQuery{}
			err := q.SetSize(tt.sizeQuery)
			if tt.expectErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.expectedSize, q.Size)
			}
		})
	}
}

func TestGetPaginationFromCtx(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		queryPage    string
		querySize    string
		expectedPage int
		expectedSize int
		expectErr    bool
	}{
		{
			name:         "no params uses defaults",
			queryPage:    "",
			querySize:    "",
			expectedPage: minPage,
			expectedSize: defaultSize,
			expectErr:    false,
		},
		{
			name:         "valid params",
			queryPage:    "3",
			querySize:    "15",
			expectedPage: 3,
			expectedSize: 15,
			expectErr:    false,
		},
		{
			name:         "invalid page",
			queryPage:    "0",
			querySize:    "10",
			expectedPage: 0,
			expectedSize: 0,
			expectErr:    true,
		},
		{
			name:         "invalid size",
			queryPage:    "1",
			querySize:    "-5",
			expectedPage: 0,
			expectedSize: 0,
			expectErr:    true,
		},
		{
			name:         "size at max is valid",
			queryPage:    "1",
			querySize:    "100",
			expectedPage: 1,
			expectedSize: 100,
			expectErr:    false,
		},
		{
			name:         "size exceeds max is error",
			queryPage:    "1",
			querySize:    "150",
			expectedPage: 0,
			expectedSize: 0,
			expectErr:    true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e := echo.New()
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			q := req.URL.Query()
			if tt.queryPage != "" {
				q.Set("page", tt.queryPage)
			}
			if tt.querySize != "" {
				q.Set("size", tt.querySize)
			}
			req.URL.RawQuery = q.Encode()
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			pq, err := GetPaginationFromCtx(c)
			if tt.expectErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.expectedPage, pq.Page)
				require.Equal(t, tt.expectedSize, pq.Size)
			}
		})
	}
}

func TestPaginationQuery_GetOffset(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		page     int
		size     int
		expected int
	}{
		{
			name:     "page 0 offset is 0",
			page:     0,
			size:     10,
			expected: 0,
		},
		{
			name:     "page 1 offset is 0",
			page:     1,
			size:     10,
			expected: 0,
		},
		{
			name:     "page 2 offset is size",
			page:     2,
			size:     10,
			expected: 10,
		},
		{
			name:     "page 5 offset is 40",
			page:     5,
			size:     10,
			expected: 40,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			q := &PaginationQuery{Page: tt.page, Size: tt.size}
			require.Equal(t, tt.expected, q.GetOffset())
		})
	}
}

func TestGetTotalPages(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		totalCount int
		pageSize   int
		expected   int
	}{
		{
			name:       "exact division",
			totalCount: 30,
			pageSize:   10,
			expected:   3,
		},
		{
			name:       "with remainder",
			totalCount: 35,
			pageSize:   10,
			expected:   4,
		},
		{
			name:       "zero count",
			totalCount: 0,
			pageSize:   10,
			expected:   0,
		},
		{
			name:       "one item",
			totalCount: 1,
			pageSize:   10,
			expected:   1,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := GetTotalPages(tt.totalCount, tt.pageSize)
			require.Equal(t, tt.expected, result)
		})
	}
}

func TestGetHasMore(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		currentPage int
		totalCount  int
		pageSize    int
		expected    bool
	}{
		{
			name:        "first page has more",
			currentPage: 1,
			totalCount:  35,
			pageSize:    10,
			expected:    true,
		},
		{
			name:        "last page has more (35/10, page 3: 3*10=30 < 35)",
			currentPage: 3,
			totalCount:  35,
			pageSize:    10,
			expected:    true,
		},
		{
			name:        "exact last page no more",
			currentPage: 4,
			totalCount:  35,
			pageSize:    10,
			expected:    false,
		},
		{
			name:        "exact division last page",
			currentPage: 3,
			totalCount:  30,
			pageSize:    10,
			expected:    false,
		},
		{
			name:        "middle page has more",
			currentPage: 2,
			totalCount:  50,
			pageSize:    10,
			expected:    true,
		},
		{
			name:        "20 records - page 1: has more",
			currentPage: 1,
			totalCount:  20,
			pageSize:    10,
			expected:    true,
		},
		{
			name:        "20 records - page 2: no more (exact)",
			currentPage: 2,
			totalCount:  20,
			pageSize:    10,
			expected:    false,
		},
		{
			name:        "20 records - page 3: no more",
			currentPage: 3,
			totalCount:  20,
			pageSize:    10,
			expected:    false,
		},
		{
			name:        "21 records - page 1: has more",
			currentPage: 1,
			totalCount:  21,
			pageSize:    10,
			expected:    true,
		},
		{
			name:        "21 records - page 2: has more (2*10=20 < 21)",
			currentPage: 2,
			totalCount:  21,
			pageSize:    10,
			expected:    true,
		},
		{
			name:        "21 records - page 3: no more",
			currentPage: 3,
			totalCount:  21,
			pageSize:    10,
			expected:    false,
		},
		{
			name:        "25 records - page 1: has more",
			currentPage: 1,
			totalCount:  25,
			pageSize:    10,
			expected:    true,
		},
		{
			name:        "25 records - page 2: has more (2*10=20 < 25)",
			currentPage: 2,
			totalCount:  25,
			pageSize:    10,
			expected:    true,
		},
		{
			name:        "25 records - page 3: no more (3*10=30 >= 25)",
			currentPage: 3,
			totalCount:  25,
			pageSize:    10,
			expected:    false,
		},
		{
			name:        "zero records - any page no more",
			currentPage: 1,
			totalCount:  0,
			pageSize:    10,
			expected:    false,
		},
		{
			name:        "one record - page 1 no more",
			currentPage: 1,
			totalCount:  1,
			pageSize:    10,
			expected:    false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := GetHasMore(tt.currentPage, tt.totalCount, tt.pageSize)
			require.Equal(t, tt.expected, result)
		})
	}
}
