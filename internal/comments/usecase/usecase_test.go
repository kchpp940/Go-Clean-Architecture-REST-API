package usecase

import (
	"context"
	"database/sql"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/opentracing/opentracing-go"
	"github.com/stretchr/testify/require"

	"github.com/AleksK1NG/api-mc/config"
	"github.com/AleksK1NG/api-mc/internal/comments"
	"github.com/AleksK1NG/api-mc/internal/comments/mock"
	"github.com/AleksK1NG/api-mc/internal/models"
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

func TestCommentsUC_Create_Success(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	authorUID := uuid.New()
	comm := &models.Comment{
		AuthorID: authorUID,
	}

	user := &models.User{
		UserID: authorUID,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, user)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "commentsUC.Create")
	defer span.Finish()

	mockCommRepo.EXPECT().Create(ctxWithTrace, gomock.Eq(comm)).Return(comm, nil)

	createdComment, err := commUC.Create(ctx, comm)
	require.NoError(t, err)
	require.NotNil(t, createdComment)
}

func TestCommentsUC_Create_ForgedAuthorForbidden(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	loggedInUserID := uuid.New()
	forgedAuthorID := uuid.New()
	comm := &models.Comment{
		AuthorID: forgedAuthorID,
	}

	user := &models.User{
		UserID: loggedInUserID,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, user)

	createdComment, err := commUC.Create(ctx, comm)
	require.Error(t, err)
	require.Nil(t, createdComment)
	require.Contains(t, err.Error(), "Forbidden")
}

func TestCommentsUC_Create_Unauthorized(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	authorUID := uuid.New()
	comm := &models.Comment{
		AuthorID: authorUID,
	}

	ctx := context.Background()

	createdComment, err := commUC.Create(ctx, comm)
	require.Error(t, err)
	require.Nil(t, createdComment)
	require.Contains(t, err.Error(), "Unauthorized")
}

func TestCommentsUC_Update(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	authorUID := uuid.New()

	comm := &models.Comment{
		CommentID: uuid.New(),
		AuthorID:  authorUID,
	}

	baseComm := &models.CommentBase{
		AuthorID: authorUID,
	}

	user := &models.User{
		UserID: authorUID,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, user)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "commentsUC.Update")
	defer span.Finish()

	mockCommRepo.EXPECT().GetByID(ctxWithTrace, gomock.Eq(comm.CommentID)).Return(baseComm, nil)
	mockCommRepo.EXPECT().Update(ctxWithTrace, gomock.Eq(comm)).Return(comm, nil)

	updatedComment, err := commUC.Update(ctx, comm)
	require.NoError(t, err)
	require.NotNil(t, updatedComment)
}

func TestCommentsUC_Delete(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	authorUID := uuid.New()

	comm := &models.Comment{
		CommentID: uuid.New(),
		AuthorID:  authorUID,
	}

	baseComm := &models.CommentBase{
		AuthorID: authorUID,
	}

	user := &models.User{
		UserID: authorUID,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, user)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "commentsUC.Delete")
	defer span.Finish()

	mockCommRepo.EXPECT().GetByID(ctxWithTrace, gomock.Eq(comm.CommentID)).Return(baseComm, nil)
	mockCommRepo.EXPECT().Delete(ctxWithTrace, gomock.Eq(comm.CommentID)).Return(nil)

	err := commUC.Delete(ctx, comm.CommentID)
	require.NoError(t, err)
	require.Nil(t, err)
}

func TestCommentsUC_GetByID(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	comm := &models.Comment{
		CommentID: uuid.New(),
	}

	baseComm := &models.CommentBase{}

	ctx := context.Background()
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "commentsUC.GetByID")
	defer span.Finish()

	mockCommRepo.EXPECT().GetByID(ctxWithTrace, gomock.Eq(comm.CommentID)).Return(baseComm, nil)

	commentBase, err := commUC.GetByID(ctx, comm.CommentID)
	require.NoError(t, err)
	require.Nil(t, err)
	require.NotNil(t, commentBase)
}

func TestCommentsUC_GetAllByNewsID(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	newsUID := uuid.New()

	comm := &models.Comment{
		CommentID: uuid.New(),
		NewsID:    newsUID,
	}

	commentsList := &models.CommentsList{}

	ctx := context.Background()
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "commentsUC.GetAllByNewsID")
	defer span.Finish()

	query := &utils.PaginationQuery{
		Size:    10,
		Page:    1,
		OrderBy: "",
	}

	mockCommRepo.EXPECT().GetAllByNewsID(ctxWithTrace, gomock.Eq(comm.NewsID), query).Return(commentsList, nil)

	commList, err := commUC.GetAllByNewsID(ctx, comm.NewsID, query)
	require.NoError(t, err)
	require.Nil(t, err)
	require.NotNil(t, commList)
}

func TestCommentsUC_Create_ReplyToRootComment_Success(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	authorUID := uuid.New()
	newsUID := uuid.New()
	parentCommentUID := uuid.New()

	parentComm := &comments.CommentWithParent{
		CommentID: parentCommentUID,
		NewsID:    newsUID,
		ParentID:  nil,
	}

	comm := &models.Comment{
		AuthorID: authorUID,
		NewsID:   newsUID,
		ParentID: &parentCommentUID,
	}

	user := &models.User{
		UserID: authorUID,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, user)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "commentsUC.Create")
	defer span.Finish()

	mockCommRepo.EXPECT().GetCommentWithParentByID(ctxWithTrace, gomock.Eq(parentCommentUID)).Return(parentComm, nil)
	mockCommRepo.EXPECT().Create(ctxWithTrace, gomock.Eq(comm)).Return(comm, nil)

	createdComment, err := commUC.Create(ctx, comm)
	require.NoError(t, err)
	require.NotNil(t, createdComment)
}

func TestCommentsUC_Create_ReplyToReply_BadRequest(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	authorUID := uuid.New()
	newsUID := uuid.New()
	parentCommentUID := uuid.New()
	grandParentCommentUID := uuid.New()

	parentComm := &comments.CommentWithParent{
		CommentID: parentCommentUID,
		NewsID:    newsUID,
		ParentID:  &grandParentCommentUID,
	}

	comm := &models.Comment{
		AuthorID: authorUID,
		NewsID:   newsUID,
		ParentID: &parentCommentUID,
	}

	user := &models.User{
		UserID: authorUID,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, user)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "commentsUC.Create")
	defer span.Finish()

	mockCommRepo.EXPECT().GetCommentWithParentByID(ctxWithTrace, gomock.Eq(parentCommentUID)).Return(parentComm, nil)

	createdComment, err := commUC.Create(ctx, comm)
	require.Error(t, err)
	require.Nil(t, createdComment)
	require.Contains(t, err.Error(), "cannot reply to a reply")
}

func TestCommentsUC_Create_InvalidParentComment_BadRequest(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	authorUID := uuid.New()
	newsUID := uuid.New()
	parentCommentUID := uuid.New()

	comm := &models.Comment{
		AuthorID: authorUID,
		NewsID:   newsUID,
		ParentID: &parentCommentUID,
	}

	user := &models.User{
		UserID: authorUID,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, user)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "commentsUC.Create")
	defer span.Finish()

	mockCommRepo.EXPECT().GetCommentWithParentByID(ctxWithTrace, gomock.Eq(parentCommentUID)).Return(nil, sql.ErrNoRows)

	createdComment, err := commUC.Create(ctx, comm)
	require.Error(t, err)
	require.Nil(t, createdComment)
}

func TestCommentsUC_Create_DifferentNewsParent_BadRequest(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	authorUID := uuid.New()
	newsUID := uuid.New()
	differentNewsUID := uuid.New()
	parentCommentUID := uuid.New()

	parentComm := &comments.CommentWithParent{
		CommentID: parentCommentUID,
		NewsID:    differentNewsUID,
		ParentID:  nil,
	}

	comm := &models.Comment{
		AuthorID: authorUID,
		NewsID:   newsUID,
		ParentID: &parentCommentUID,
	}

	user := &models.User{
		UserID: authorUID,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, user)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "commentsUC.Create")
	defer span.Finish()

	mockCommRepo.EXPECT().GetCommentWithParentByID(ctxWithTrace, gomock.Eq(parentCommentUID)).Return(parentComm, nil)

	createdComment, err := commUC.Create(ctx, comm)
	require.Error(t, err)
	require.Nil(t, createdComment)
	require.Contains(t, err.Error(), "different news")
}

func TestCommentsUC_Approve_AdminSuccess(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	commID := uuid.New()
	adminRole := "admin"
	adminUser := &models.User{
		UserID: uuid.New(),
		Role:   &adminRole,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, adminUser)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "commentsUC.Approve")
	defer span.Finish()

	approvedComm := &models.Comment{
		CommentID: commID,
		Status:    models.CommentStatusApproved,
	}

	mockCommRepo.EXPECT().UpdateStatus(ctxWithTrace, gomock.Eq(commID), gomock.Eq(models.CommentStatusApproved)).Return(approvedComm, nil)

	result, err := commUC.Approve(ctx, commID)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, models.CommentStatusApproved, result.Status)
}

func TestCommentsUC_Approve_NonAdminForbidden(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	commID := uuid.New()
	userRole := "user"
	normalUser := &models.User{
		UserID: uuid.New(),
		Role:   &userRole,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, normalUser)

	result, err := commUC.Approve(ctx, commID)
	require.Error(t, err)
	require.Nil(t, result)
	require.Contains(t, err.Error(), "Forbidden")
}

func TestCommentsUC_Reject_AdminSuccess(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	commID := uuid.New()
	adminRole := "admin"
	adminUser := &models.User{
		UserID: uuid.New(),
		Role:   &adminRole,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, adminUser)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "commentsUC.Reject")
	defer span.Finish()

	rejectedComm := &models.Comment{
		CommentID: commID,
		Status:    models.CommentStatusRejected,
	}

	mockCommRepo.EXPECT().UpdateStatus(ctxWithTrace, gomock.Eq(commID), gomock.Eq(models.CommentStatusRejected)).Return(rejectedComm, nil)

	result, err := commUC.Reject(ctx, commID)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, models.CommentStatusRejected, result.Status)
}

func TestCommentsUC_Reject_NonAdminForbidden(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	commID := uuid.New()
	userRole := "user"
	normalUser := &models.User{
		UserID: uuid.New(),
		Role:   &userRole,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, normalUser)

	result, err := commUC.Reject(ctx, commID)
	require.Error(t, err)
	require.Nil(t, result)
	require.Contains(t, err.Error(), "Forbidden")
}

func TestCommentsUC_GetByAuthorID_Success(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	authorID := uuid.New()
	user := &models.User{
		UserID: authorID,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, user)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "commentsUC.GetByAuthorID")
	defer span.Finish()

	query := &utils.PaginationQuery{
		Size: 10,
		Page: 1,
	}

	commentsList := &models.CommentsList{
		TotalCount: 5,
		Comments: []*models.CommentBase{
			{Status: models.CommentStatusPending},
			{Status: models.CommentStatusApproved},
		},
	}

	mockCommRepo.EXPECT().GetByAuthorID(ctxWithTrace, gomock.Eq(authorID), query).Return(commentsList, nil)

	result, err := commUC.GetByAuthorID(ctx, query)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, 5, result.TotalCount)
}

func TestCommentsUC_GetByAuthorID_Unauthorized(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	ctx := context.Background()

	query := &utils.PaginationQuery{
		Size: 10,
		Page: 1,
	}

	result, err := commUC.GetByAuthorID(ctx, query)
	require.Error(t, err)
	require.Nil(t, result)
	require.Contains(t, err.Error(), "Unauthorized")
}

func TestCommentStatus_IsValid(t *testing.T) {
	t.Parallel()

	require.True(t, models.CommentStatusPending.IsValid())
	require.True(t, models.CommentStatusApproved.IsValid())
	require.True(t, models.CommentStatusRejected.IsValid())
	require.False(t, models.CommentStatus("invalid").IsValid())
}
