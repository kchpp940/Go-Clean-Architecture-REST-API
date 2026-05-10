package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"

	"github.com/AleksK1NG/api-mc/config"
	"github.com/AleksK1NG/api-mc/internal/comments/mock"
	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/AleksK1NG/api-mc/pkg/converter"
	"github.com/AleksK1NG/api-mc/pkg/httpErrors"
	"github.com/AleksK1NG/api-mc/pkg/logger"
	"github.com/AleksK1NG/api-mc/pkg/utils"
)

func newCommentsTestLogger() logger.Logger {
	cfg := &config.Config{
		Server: config.ServerConfig{
			Mode: "Development",
		},
		Logger: config.Logger{
			Development: true,
			Level:       "error",
			Encoding:    "console",
		},
	}
	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	return apiLogger
}

func TestCommentsHandlers_Create_Normal(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.Create()

	userID := uuid.New()
	newsUID := uuid.New()
	type CreateCommentReq struct {
		NewsID  uuid.UUID `json:"news_id"`
		Message string    `json:"message"`
	}
	reqBody := &CreateCommentReq{
		NewsID:  newsUID,
		Message: "this is a valid comment message",
	}

	buf, err := converter.AnyToBytesBuffer(reqBody)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/comments", strings.NewReader(buf.String()))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	res := httptest.NewRecorder()
	u := &models.User{
		UserID: userID,
	}
	ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, u)
	req = req.WithContext(ctxWithValue)

	e := echo.New()
	ctx := e.NewContext(req, res)

	mockComm := &models.Comment{
		AuthorID: userID,
		NewsID:   newsUID,
		Message:  "this is a valid comment message",
	}

	mockCommUC.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, c *models.Comment) (*models.Comment, error) {
			require.Equal(t, userID, c.AuthorID)
			require.Equal(t, newsUID, c.NewsID)
			require.Equal(t, "this is a valid comment message", c.Message)
			return mockComm, nil
		},
	)

	err = handlerFunc(ctx)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, res.Code)
}

func TestCommentsHandlers_Create_ForgedAuthorIDIgnored(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.Create()

	loggedInUserID := uuid.New()
	forgedAuthorID := uuid.New()
	newsUID := uuid.New()
	type CreateCommentReq struct {
		AuthorID uuid.UUID `json:"author_id"`
		NewsID   uuid.UUID `json:"news_id"`
		Message  string    `json:"message"`
	}
	reqBody := &CreateCommentReq{
		AuthorID: forgedAuthorID,
		NewsID:   newsUID,
		Message:  "this is a valid comment message",
	}

	buf, err := converter.AnyToBytesBuffer(reqBody)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/comments", strings.NewReader(buf.String()))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	res := httptest.NewRecorder()
	u := &models.User{
		UserID: loggedInUserID,
	}
	ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, u)
	req = req.WithContext(ctxWithValue)

	e := echo.New()
	ctx := e.NewContext(req, res)

	mockComm := &models.Comment{
		AuthorID: loggedInUserID,
		NewsID:   newsUID,
		Message:  "this is a valid comment message",
	}

	mockCommUC.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, c *models.Comment) (*models.Comment, error) {
			require.Equal(t, loggedInUserID, c.AuthorID, "AuthorID should be from logged in user, not the forged one")
			require.NotEqual(t, forgedAuthorID, c.AuthorID, "Forged author_id should be ignored")
			require.Equal(t, newsUID, c.NewsID)
			require.Equal(t, "this is a valid comment message", c.Message)
			return mockComm, nil
		},
	)

	err = handlerFunc(ctx)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, res.Code)
}

func TestCommentsHandlers_Create_Unauthorized(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.Create()

	newsUID := uuid.New()
	type CreateCommentReq struct {
		NewsID  uuid.UUID `json:"news_id"`
		Message string    `json:"message"`
	}
	reqBody := &CreateCommentReq{
		NewsID:  newsUID,
		Message: "this is a valid comment message",
	}

	buf, err := converter.AnyToBytesBuffer(reqBody)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/comments", strings.NewReader(buf.String()))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	res := httptest.NewRecorder()

	e := echo.New()
	ctx := e.NewContext(req, res)

	err = handlerFunc(ctx)
	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, res.Code)
}

func TestCommentsHandlers_GetByID(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.GetByID()

	r := httptest.NewRequest(http.MethodGet, "/api/v1/comments/5c9a9d67-ad38-499c-9858-086bfdeaf7d2", nil)
	w := httptest.NewRecorder()
	e := echo.New()
	c := e.NewContext(r, w)
	c.SetParamNames("comment_id")
	c.SetParamValues("5c9a9d67-ad38-499c-9858-086bfdeaf7d2")

	comm := &models.CommentBase{}

	mockCommUC.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(comm, nil)

	err := handlerFunc(c)
	require.NoError(t, err)
}

func TestCommentsHandlers_Delete(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.Delete()

	commID := uuid.New()

	r := httptest.NewRequest(http.MethodDelete, "/api/v1/comments/"+commID.String(), nil)
	w := httptest.NewRecorder()
	e := echo.New()
	c := e.NewContext(r, w)
	c.SetParamNames("comment_id")
	c.SetParamValues(commID.String())

	mockCommUC.EXPECT().Delete(gomock.Any(), commID).Return(nil)

	err := handlerFunc(c)
	require.NoError(t, err)
}

func TestCommentsHandlers_GetAllByNewsID_DefaultPagination(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.GetAllByNewsID()

	newsID := uuid.New()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/comments/byNewsId/"+newsID.String(), nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("news_id")
	c.SetParamValues(newsID.String())

	mockCommentsList := &models.CommentsList{
		TotalCount: 100,
		TotalPages: 10,
		Page:       1,
		Size:       10,
		HasMore:    true,
		Comments:   []*models.CommentBase{},
	}

	mockCommUC.EXPECT().GetAllByNewsID(gomock.Any(), gomock.Eq(newsID), gomock.Any()).DoAndReturn(
		func(ctx context.Context, nID uuid.UUID, pq *utils.PaginationQuery) (*models.CommentsList, error) {
			require.Equal(t, 1, pq.Page)
			require.Equal(t, 10, pq.Size)
			return mockCommentsList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestCommentsHandlers_GetAllByNewsID_ValidPagination(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.GetAllByNewsID()

	newsID := uuid.New()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/comments/byNewsId/"+newsID.String()+"?page=2&size=25", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("news_id")
	c.SetParamValues(newsID.String())

	mockCommentsList := &models.CommentsList{
		TotalCount: 100,
		TotalPages: 4,
		Page:       2,
		Size:       25,
		HasMore:    true,
		Comments:   []*models.CommentBase{},
	}

	mockCommUC.EXPECT().GetAllByNewsID(gomock.Any(), gomock.Eq(newsID), gomock.Any()).DoAndReturn(
		func(ctx context.Context, nID uuid.UUID, pq *utils.PaginationQuery) (*models.CommentsList, error) {
			require.Equal(t, 2, pq.Page)
			require.Equal(t, 25, pq.Size)
			return mockCommentsList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestCommentsHandlers_GetAllByNewsID_InvalidPage(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.GetAllByNewsID()

	newsID := uuid.New()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/comments/byNewsId/"+newsID.String()+"?page=0", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("news_id")
	c.SetParamValues(newsID.String())

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestCommentsHandlers_GetAllByNewsID_InvalidSize(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.GetAllByNewsID()

	newsID := uuid.New()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/comments/byNewsId/"+newsID.String()+"?size=-10", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("news_id")
	c.SetParamValues(newsID.String())

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestCommentsHandlers_GetAllByNewsID_NonNumericPage(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.GetAllByNewsID()

	newsID := uuid.New()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/comments/byNewsId/"+newsID.String()+"?page=invalid", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("news_id")
	c.SetParamValues(newsID.String())

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestCommentsHandlers_GetAllByNewsID_SizeExceedsMaxIsError(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.GetAllByNewsID()

	newsID := uuid.New()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/comments/byNewsId/"+newsID.String()+"?size=300", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("news_id")
	c.SetParamValues(newsID.String())

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestCommentsHandlers_GetAllByNewsID_DefaultPagination_ResponseBody(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.GetAllByNewsID()

	newsID := uuid.New()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/comments/byNewsId/"+newsID.String(), nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("news_id")
	c.SetParamValues(newsID.String())

	mockCommentsList := &models.CommentsList{
		TotalCount: 35,
		TotalPages: 4,
		Page:       1,
		Size:       10,
		HasMore:    true,
		Comments:   []*models.CommentBase{},
	}

	mockCommUC.EXPECT().GetAllByNewsID(gomock.Any(), gomock.Eq(newsID), gomock.Any()).DoAndReturn(
		func(ctx context.Context, nID uuid.UUID, pq *utils.PaginationQuery) (*models.CommentsList, error) {
			require.Equal(t, 1, pq.Page)
			require.Equal(t, 10, pq.Size)
			return mockCommentsList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)

	var response models.CommentsList
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	require.Equal(t, 1, response.Page)
	require.Equal(t, 10, response.Size)
	require.Equal(t, 4, response.TotalPages)
	require.True(t, response.HasMore)
	require.Equal(t, 35, response.TotalCount)
}

func TestCommentsHandlers_Create_RootComment(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.Create()

	userID := uuid.New()
	newsUID := uuid.New()
	jsonBody := `{"news_id":"` + newsUID.String() + `","message":"this is a valid root comment"}`

	req := httptest.NewRequest(http.MethodPost, "/api/v1/comments", strings.NewReader(jsonBody))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	res := httptest.NewRecorder()
	u := &models.User{
		UserID: userID,
	}
	ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, u)
	req = req.WithContext(ctxWithValue)

	e := echo.New()
	ctx := e.NewContext(req, res)

	mockComm := &models.Comment{
		CommentID: uuid.New(),
		AuthorID:  userID,
		NewsID:    newsUID,
		ParentID:  nil,
		Message:   "this is a valid root comment",
	}

	mockCommUC.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, c *models.Comment) (*models.Comment, error) {
			require.Equal(t, userID, c.AuthorID)
			require.Equal(t, newsUID, c.NewsID)
			require.Nil(t, c.ParentID)
			require.Equal(t, "this is a valid root comment", c.Message)
			return mockComm, nil
		},
	)

	err := handlerFunc(ctx)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, res.Code)

	var response models.Comment
	err = json.Unmarshal(res.Body.Bytes(), &response)
	require.NoError(t, err)
	require.Nil(t, response.ParentID)
}

func TestCommentsHandlers_Create_ReplyComment(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.Create()

	userID := uuid.New()
	newsUID := uuid.New()
	parentCommentUID := uuid.New()
	jsonBody := `{"news_id":"` + newsUID.String() + `","parent_id":"` + parentCommentUID.String() + `","message":"this is a valid reply comment"}`

	req := httptest.NewRequest(http.MethodPost, "/api/v1/comments", strings.NewReader(jsonBody))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	res := httptest.NewRecorder()
	u := &models.User{
		UserID: userID,
	}
	ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, u)
	req = req.WithContext(ctxWithValue)

	e := echo.New()
	ctx := e.NewContext(req, res)

	mockComm := &models.Comment{
		CommentID: uuid.New(),
		AuthorID:  userID,
		NewsID:    newsUID,
		ParentID:  &parentCommentUID,
		Message:   "this is a valid reply comment",
	}

	mockCommUC.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, c *models.Comment) (*models.Comment, error) {
			require.Equal(t, userID, c.AuthorID)
			require.Equal(t, newsUID, c.NewsID)
			require.NotNil(t, c.ParentID)
			require.Equal(t, parentCommentUID, *c.ParentID)
			require.Equal(t, "this is a valid reply comment", c.Message)
			return mockComm, nil
		},
	)

	err := handlerFunc(ctx)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, res.Code)

	var response models.Comment
	err = json.Unmarshal(res.Body.Bytes(), &response)
	require.NoError(t, err)
	require.NotNil(t, response.ParentID)
	require.Equal(t, parentCommentUID, *response.ParentID)
}

func TestCommentsHandlers_Create_InvalidParentComment(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.Create()

	userID := uuid.New()
	newsUID := uuid.New()
	invalidParentUID := uuid.New()
	jsonBody := `{"news_id":"` + newsUID.String() + `","parent_id":"` + invalidParentUID.String() + `","message":"this is a reply to non-existent comment"}`

	req := httptest.NewRequest(http.MethodPost, "/api/v1/comments", strings.NewReader(jsonBody))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	res := httptest.NewRecorder()
	u := &models.User{
		UserID: userID,
	}
	ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, u)
	req = req.WithContext(ctxWithValue)

	e := echo.New()
	ctx := e.NewContext(req, res)

	badRequestErr := httpErrors.NewBadRequestError("InvalidParentComment")
	mockCommUC.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil, badRequestErr)

	err := handlerFunc(ctx)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, res.Code)
}

func TestCommentsHandlers_Create_ReplyToReplyRejected(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.Create()

	userID := uuid.New()
	newsUID := uuid.New()
	replyCommentUID := uuid.New()
	jsonBody := `{"news_id":"` + newsUID.String() + `","parent_id":"` + replyCommentUID.String() + `","message":"trying to reply to a reply which is not allowed"}`

	req := httptest.NewRequest(http.MethodPost, "/api/v1/comments", strings.NewReader(jsonBody))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	res := httptest.NewRecorder()
	u := &models.User{
		UserID: userID,
	}
	ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, u)
	req = req.WithContext(ctxWithValue)

	e := echo.New()
	ctx := e.NewContext(req, res)

	nestedReplyErr := httpErrors.NewBadRequestError("cannot reply to a reply, only one level of nesting is allowed")
	mockCommUC.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil, nestedReplyErr)

	err := handlerFunc(ctx)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, res.Code)
}

func TestCommentsHandlers_GetAllByNewsID_CommentsWithRepliesStructure(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.GetAllByNewsID()

	newsID := uuid.New()
	rootCommentID := uuid.New()
	replyCommentID := uuid.New()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/comments/byNewsId/"+newsID.String(), nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("news_id")
	c.SetParamValues(newsID.String())

	rootComment := &models.CommentBase{
		CommentID: rootCommentID,
		AuthorID:  uuid.New(),
		Author:    "Root Author",
		Message:   "This is a root comment",
		Status:    models.CommentStatusApproved,
		Replies: []*models.CommentBase{
			{
				CommentID: replyCommentID,
				AuthorID:  uuid.New(),
				ParentID:  &rootCommentID,
				Author:    "Reply Author",
				Message:   "This is a reply",
				Status:    models.CommentStatusApproved,
			},
		},
	}

	mockCommentsList := &models.CommentsList{
		TotalCount: 1,
		TotalPages: 1,
		Page:       1,
		Size:       10,
		HasMore:    false,
		Comments:   []*models.CommentBase{rootComment},
	}

	mockCommUC.EXPECT().GetAllByNewsID(gomock.Any(), gomock.Eq(newsID), gomock.Any()).Return(mockCommentsList, nil)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)

	var response models.CommentsList
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)

	require.Len(t, response.Comments, 1, "Should only have root comments at top level")

	rootComm := response.Comments[0]
	require.Equal(t, rootCommentID, rootComm.CommentID)
	require.Nil(t, rootComm.ParentID, "Root comment should not have parent_id")
	require.Equal(t, models.CommentStatusApproved, rootComm.Status, "Public comments should be approved")

	require.NotNil(t, rootComm.Replies, "Root comment should have replies")
	require.Len(t, rootComm.Replies, 1)

	reply := rootComm.Replies[0]
	require.Equal(t, replyCommentID, reply.CommentID)
	require.NotNil(t, reply.ParentID, "Reply should have parent_id")
	require.Equal(t, rootCommentID, *reply.ParentID)
	require.Equal(t, models.CommentStatusApproved, reply.Status, "Public replies should be approved")
}

func TestCommentsHandlers_Approve(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.Approve()

	commentID := uuid.New()
	adminRole := "admin"
	adminUser := &models.User{
		UserID: uuid.New(),
		Role:   &adminRole,
	}

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/comments/"+commentID.String()+"/approve", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, adminUser)
	req = req.WithContext(ctxWithValue)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("comment_id")
	c.SetParamValues(commentID.String())

	approvedComment := &models.Comment{
		CommentID: commentID,
		Status:    models.CommentStatusApproved,
	}

	mockCommUC.EXPECT().Approve(gomock.Any(), gomock.Eq(commentID)).Return(approvedComment, nil)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)

	var response models.Comment
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	require.Equal(t, commentID, response.CommentID)
	require.Equal(t, models.CommentStatusApproved, response.Status)
}

func TestCommentsHandlers_Reject(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.Reject()

	commentID := uuid.New()
	adminRole := "admin"
	adminUser := &models.User{
		UserID: uuid.New(),
		Role:   &adminRole,
	}

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/comments/"+commentID.String()+"/reject", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, adminUser)
	req = req.WithContext(ctxWithValue)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("comment_id")
	c.SetParamValues(commentID.String())

	rejectedComment := &models.Comment{
		CommentID: commentID,
		Status:    models.CommentStatusRejected,
	}

	mockCommUC.EXPECT().Reject(gomock.Any(), gomock.Eq(commentID)).Return(rejectedComment, nil)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)

	var response models.Comment
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	require.Equal(t, commentID, response.CommentID)
	require.Equal(t, models.CommentStatusRejected, response.Status)
}

func TestCommentsHandlers_GetByAuthorID(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.GetByAuthorID()

	userID := uuid.New()
	user := &models.User{
		UserID: userID,
	}

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/comments/mine", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, user)
	req = req.WithContext(ctxWithValue)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockCommentsList := &models.CommentsList{
		TotalCount: 2,
		TotalPages: 1,
		Page:       1,
		Size:       10,
		HasMore:    false,
		Comments: []*models.CommentBase{
			{Status: models.CommentStatusPending},
			{Status: models.CommentStatusApproved},
		},
	}

	mockCommUC.EXPECT().GetByAuthorID(gomock.Any(), gomock.Any()).Return(mockCommentsList, nil)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)

	var response models.CommentsList
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	require.Equal(t, 2, response.TotalCount)
	require.Len(t, response.Comments, 2)
}

func TestCommentsHandlers_Create_CommentHasPendingStatus(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommUC := mock.NewMockUseCase(ctrl)

	commHandlers := NewCommentsHandlers(nil, mockCommUC, apiLogger)
	handlerFunc := commHandlers.Create()

	userID := uuid.New()
	newsUID := uuid.New()
	type CreateCommentReq struct {
		NewsID  uuid.UUID `json:"news_id"`
		Message string    `json:"message"`
	}
	reqBody := &CreateCommentReq{
		NewsID:  newsUID,
		Message: "this is a valid comment message",
	}

	buf, err := converter.AnyToBytesBuffer(reqBody)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/comments", strings.NewReader(buf.String()))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	res := httptest.NewRecorder()
	u := &models.User{
		UserID: userID,
	}
	ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, u)
	req = req.WithContext(ctxWithValue)

	e := echo.New()
	ctx := e.NewContext(req, res)

	mockComm := &models.Comment{
		CommentID: uuid.New(),
		AuthorID:  userID,
		NewsID:    newsUID,
		Message:   "this is a valid comment message",
		Status:    models.CommentStatusPending,
	}

	mockCommUC.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, c *models.Comment) (*models.Comment, error) {
			require.Equal(t, userID, c.AuthorID)
			require.Equal(t, newsUID, c.NewsID)
			require.Equal(t, "this is a valid comment message", c.Message)
			return mockComm, nil
		},
	)

	err = handlerFunc(ctx)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, res.Code)

	var response models.Comment
	err = json.Unmarshal(res.Body.Bytes(), &response)
	require.NoError(t, err)
	require.Equal(t, models.CommentStatusPending, response.Status, "Newly created comments should have pending status")
}
