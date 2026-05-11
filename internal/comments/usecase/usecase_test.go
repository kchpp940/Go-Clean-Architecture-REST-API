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

func TestCommentsUC_GetPublicCommentsByNewsID(t *testing.T) {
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
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "commentsUC.GetPublicCommentsByNewsID")
	defer span.Finish()

	query := &utils.PaginationQuery{
		Size:    10,
		Page:    1,
		OrderBy: "",
	}

	mockCommRepo.EXPECT().GetPublicCommentsByNewsID(ctxWithTrace, gomock.Eq(comm.NewsID), query).Return(commentsList, nil)

	commList, err := commUC.GetPublicCommentsByNewsID(ctx, comm.NewsID, query)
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

func TestCommentsUC_UpdateStatus_Success(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	commentID := uuid.New()
	approvedStatus := models.CommentStatusApproved

	updatedComm := &models.Comment{
		CommentID: commentID,
		Status:    approvedStatus,
	}

	ctx := context.Background()
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "commentsUC.UpdateStatus")
	defer span.Finish()

	mockCommRepo.EXPECT().UpdateStatus(ctxWithTrace, gomock.Eq(commentID), gomock.Eq(approvedStatus)).Return(updatedComm, nil)

	result, err := commUC.UpdateStatus(ctx, commentID, approvedStatus)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, approvedStatus, result.Status)
}

func TestCommentsUC_UpdateStatus_InvalidStatus(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	commentID := uuid.New()
	invalidStatus := models.CommentStatus("invalid")

	ctx := context.Background()

	result, err := commUC.UpdateStatus(ctx, commentID, invalidStatus)
	require.Error(t, err)
	require.Nil(t, result)
	require.Contains(t, err.Error(), "invalid comment status")
}

func TestCommentsUC_GetCommentsByAuthor_Success(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	authorUID := uuid.New()

	user := &models.User{
		UserID: authorUID,
	}

	commentsList := &models.CommentsList{
		TotalCount: 2,
		TotalPages: 1,
		Page:       1,
		Size:       10,
		HasMore:    false,
		Comments: []*models.CommentBase{
			{
				CommentID: uuid.New(),
				AuthorID:  authorUID,
				Status:    models.CommentStatusPending,
			},
			{
				CommentID: uuid.New(),
				AuthorID:  authorUID,
				Status:    models.CommentStatusApproved,
			},
		},
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, user)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "commentsUC.GetCommentsByAuthor")
	defer span.Finish()

	query := &utils.PaginationQuery{
		Size: 10,
		Page: 1,
	}

	mockCommRepo.EXPECT().GetCommentsByAuthor(ctxWithTrace, gomock.Eq(authorUID), query).Return(commentsList, nil)

	result, err := commUC.GetCommentsByAuthor(ctx, authorUID, query)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, 2, result.TotalCount)
	require.Len(t, result.Comments, 2)
}

func TestCommentsUC_GetCommentsByAuthor_Forbidden(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	authorUID := uuid.New()
	loggedInUserID := uuid.New()

	user := &models.User{
		UserID: loggedInUserID,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, user)

	query := &utils.PaginationQuery{
		Size: 10,
		Page: 1,
	}

	result, err := commUC.GetCommentsByAuthor(ctx, authorUID, query)
	require.Error(t, err)
	require.Nil(t, result)
	require.Contains(t, err.Error(), "Forbidden")
}

func TestCommentsUC_GetPublicCommentsByNewsID_OnlyApproved(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	newsUID := uuid.New()
	rootCommentID := uuid.New()
	replyCommentID := uuid.New()

	approvedRootComment := &models.CommentBase{
		CommentID: rootCommentID,
		Status:    models.CommentStatusApproved,
		Replies: []*models.CommentBase{
			{
				CommentID: replyCommentID,
				Status:    models.CommentStatusApproved,
			},
		},
	}

	commentsList := &models.CommentsList{
		TotalCount: 1,
		TotalPages: 1,
		Page:       1,
		Size:       10,
		HasMore:    false,
		Comments:   []*models.CommentBase{approvedRootComment},
	}

	ctx := context.Background()
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "commentsUC.GetPublicCommentsByNewsID")
	defer span.Finish()

	query := &utils.PaginationQuery{
		Size: 10,
		Page: 1,
	}

	mockCommRepo.EXPECT().GetPublicCommentsByNewsID(ctxWithTrace, gomock.Eq(newsUID), query).Return(commentsList, nil)

	result, err := commUC.GetPublicCommentsByNewsID(ctx, newsUID, query)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, 1, result.TotalCount, "Total count should only count root comments, not replies")
	require.Len(t, result.Comments, 1)
	require.Equal(t, models.CommentStatusApproved, result.Comments[0].Status)
	require.Len(t, result.Comments[0].Replies, 1)
	require.Equal(t, models.CommentStatusApproved, result.Comments[0].Replies[0].Status)
}

func TestCommentsUC_GetAllCommentsForAdmin_Success(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	commentsList := &models.CommentsList{
		TotalCount: 3,
		TotalPages: 1,
		Page:       1,
		Size:       10,
		HasMore:    false,
		Comments: []*models.CommentBase{
			{
				CommentID: uuid.New(),
				Status:    models.CommentStatusPending,
			},
			{
				CommentID: uuid.New(),
				Status:    models.CommentStatusApproved,
			},
			{
				CommentID: uuid.New(),
				Status:    models.CommentStatusRejected,
			},
		},
	}

	ctx := context.Background()
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "commentsUC.GetAllCommentsForAdmin")
	defer span.Finish()

	query := &comments.CommentQuery{
		Page: 1,
		Size: 10,
	}

	mockCommRepo.EXPECT().GetAllCommentsForAdmin(ctxWithTrace, gomock.Any()).Return(commentsList, nil)

	result, err := commUC.GetAllCommentsForAdmin(ctx, query)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, 3, result.TotalCount)
	require.Len(t, result.Comments, 3)
}

func TestCommentsUC_ApproveFlow_PendingNotInPublicList_ThenApprovedAppears(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newCommentsTestLogger()
	mockCommRepo := mock.NewMockRepository(ctrl)
	commUC := NewCommentsUseCase(nil, mockCommRepo, apiLogger)

	newsUID := uuid.New()
	pendingCommentID := uuid.New()
	approvedCommentID := uuid.New()

	ctx := context.Background()
	query := &utils.PaginationQuery{
		Size: 10,
		Page: 1,
	}

	span1, ctxWithTrace1 := opentracing.StartSpanFromContext(ctx, "commentsUC.GetPublicCommentsByNewsID")
	defer span1.Finish()

	emptyCommentsList := &models.CommentsList{
		TotalCount: 0,
		TotalPages: 0,
		Page:       1,
		Size:       10,
		HasMore:    false,
		Comments:   []*models.CommentBase{},
	}

	mockCommRepo.EXPECT().GetPublicCommentsByNewsID(ctxWithTrace1, gomock.Eq(newsUID), query).Return(emptyCommentsList, nil)

	resultBeforeApprove, err := commUC.GetPublicCommentsByNewsID(ctx, newsUID, query)
	require.NoError(t, err)
	require.NotNil(t, resultBeforeApprove)
	require.Equal(t, 0, resultBeforeApprove.TotalCount)
	require.Len(t, resultBeforeApprove.Comments, 0)

	span2, ctxWithTrace2 := opentracing.StartSpanFromContext(ctx, "commentsUC.UpdateStatus")
	defer span2.Finish()

	approvedComment := &models.Comment{
		CommentID: pendingCommentID,
		Status:    models.CommentStatusApproved,
	}

	mockCommRepo.EXPECT().UpdateStatus(ctxWithTrace2, gomock.Eq(pendingCommentID), gomock.Eq(models.CommentStatusApproved)).Return(approvedComment, nil)

	updatedComment, err := commUC.UpdateStatus(ctx, pendingCommentID, models.CommentStatusApproved)
	require.NoError(t, err)
	require.NotNil(t, updatedComment)
	require.Equal(t, models.CommentStatusApproved, updatedComment.Status)

	span3, ctxWithTrace3 := opentracing.StartSpanFromContext(ctx, "commentsUC.GetPublicCommentsByNewsID")
	defer span3.Finish()

	approvedCommentsList := &models.CommentsList{
		TotalCount: 1,
		TotalPages: 1,
		Page:       1,
		Size:       10,
		HasMore:    false,
		Comments: []*models.CommentBase{
			{
				CommentID: approvedCommentID,
				Status:    models.CommentStatusApproved,
			},
		},
	}

	mockCommRepo.EXPECT().GetPublicCommentsByNewsID(ctxWithTrace3, gomock.Eq(newsUID), query).Return(approvedCommentsList, nil)

	resultAfterApprove, err := commUC.GetPublicCommentsByNewsID(ctx, newsUID, query)
	require.NoError(t, err)
	require.NotNil(t, resultAfterApprove)
	require.Equal(t, 1, resultAfterApprove.TotalCount)
	require.Len(t, resultAfterApprove.Comments, 1)
	require.Equal(t, models.CommentStatusApproved, resultAfterApprove.Comments[0].Status)
}
