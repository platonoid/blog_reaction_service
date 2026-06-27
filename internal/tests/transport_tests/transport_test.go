package transporttests

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"blogreactionservice/internal/models"
	"blogreactionservice/internal/services"
	"blogreactionservice/internal/transport"
	postspb "blogreactionservice/protos/posts"
	"blogreactionservice/protos/reactions"
	userspb "blogreactionservice/protos/users"
)

type stubPostClient struct {
	posts []*postspb.Post
	err   error
}

func (s *stubPostClient) QueryPosts(_ context.Context, _ *postspb.QueryPostsRequest, _ ...grpc.CallOption) (*postspb.QueryPostsResponse, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &postspb.QueryPostsResponse{Posts: s.posts}, nil
}

func (s *stubPostClient) CreatePost(_ context.Context, _ *postspb.CreatePostRequest, _ ...grpc.CallOption) (*postspb.CreatePostResponse, error) {
	return nil, nil
}

func (s *stubPostClient) UpdatePost(_ context.Context, _ *postspb.UpdatePostRequest, _ ...grpc.CallOption) (*postspb.UpdatePostResponse, error) {
	return nil, nil
}

func (s *stubPostClient) DeletePost(_ context.Context, _ *postspb.DeletePostRequest, _ ...grpc.CallOption) (*postspb.DeletePostResponse, error) {
	return nil, nil
}

type stubUserClient struct {
	userID string
	err    error
}

func (s *stubUserClient) FindUserById(_ context.Context, _ *userspb.FindUserByIdRequest, _ ...grpc.CallOption) (*userspb.FindUserByIdResponse, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &userspb.FindUserByIdResponse{UserId: s.userID}, nil
}

func (s *stubUserClient) CreateUser(_ context.Context, _ *userspb.CreateUserRequest, _ ...grpc.CallOption) (*userspb.CreateUserResponse, error) {
	return nil, nil
}

type stubRepo struct {
	count uint64
	err   error
}

func (r *stubRepo) IncrementReaction(_ context.Context, _ uuid.UUID, _ uuid.UUID, _ models.ReactionType) error {
	return r.err
}

func (r *stubRepo) DecrementReaction(_ context.Context, _ uuid.UUID, _ uuid.UUID, _ models.ReactionType) error {
	return r.err
}

func (r *stubRepo) GetReactionsCount(_ context.Context, _ uuid.UUID, _ models.ReactionType) (uint64, error) {
	return r.count, r.err
}

func newHandler(postID string, userID string, repoCount uint64) *transport.Handler {
	postClient := &stubPostClient{posts: []*postspb.Post{{PostId: postID}}}
	userClient := &stubUserClient{userID: userID}
	repo := &stubRepo{count: repoCount}
	svc := services.NewReactionService(postClient, userClient, repo)
	return transport.NewHandler(svc)
}

func TestHandler_AddReaction_OK(t *testing.T) {
	postID := uuid.New().String()
	userID := uuid.New().String()
	h := newHandler(postID, userID, 0)

	resp, err := h.AddReaction(context.Background(), &reactions.AddReactionRequest{PostId: postID, UserId: userID, ReactionType: reactions.ReactionType_REACTION_TYPE_LIKE})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.Success {
		t.Fatal("expected success=true")
	}
}

func TestHandler_AddReaction_InvalidPostID(t *testing.T) {
	h := newHandler(uuid.New().String(), uuid.New().String(), 0)

	_, err := h.AddReaction(context.Background(), &reactions.AddReactionRequest{PostId: "not-a-uuid", UserId: uuid.New().String(), ReactionType: reactions.ReactionType_REACTION_TYPE_LIKE})
	assertGRPCCode(t, err, codes.InvalidArgument)
}

func TestHandler_AddReaction_InvalidUserID(t *testing.T) {
	postID := uuid.New().String()
	h := newHandler(postID, uuid.New().String(), 0)

	_, err := h.AddReaction(context.Background(), &reactions.AddReactionRequest{PostId: postID, UserId: "not-a-uuid", ReactionType: reactions.ReactionType_REACTION_TYPE_HEART})
	assertGRPCCode(t, err, codes.InvalidArgument)
}

func TestHandler_AddReaction_UnspecifiedReactionType(t *testing.T) {
	postID := uuid.New().String()
	userID := uuid.New().String()
	h := newHandler(postID, userID, 0)

	_, err := h.AddReaction(context.Background(), &reactions.AddReactionRequest{PostId: postID, UserId: userID, ReactionType: reactions.ReactionType_REACTION_TYPE_UNSPECIFIED})
	assertGRPCCode(t, err, codes.InvalidArgument)
}

func TestHandler_AddReaction_PostNotFound(t *testing.T) {
	postID := uuid.New().String()
	userID := uuid.New().String()
	svc := services.NewReactionService(&stubPostClient{posts: nil}, &stubUserClient{userID: userID}, &stubRepo{})
	h := transport.NewHandler(svc)

	_, err := h.AddReaction(context.Background(), &reactions.AddReactionRequest{PostId: postID, UserId: userID, ReactionType: reactions.ReactionType_REACTION_TYPE_FIRE})
	assertGRPCCode(t, err, codes.NotFound)
}

func TestHandler_AddReaction_UserNotFound(t *testing.T) {
	postID := uuid.New().String()
	userID := uuid.New().String()
	svc := services.NewReactionService(&stubPostClient{posts: []*postspb.Post{{PostId: postID}}}, &stubUserClient{userID: ""}, &stubRepo{})
	h := transport.NewHandler(svc)

	_, err := h.AddReaction(context.Background(), &reactions.AddReactionRequest{PostId: postID, UserId: userID, ReactionType: reactions.ReactionType_REACTION_TYPE_DISLIKE})
	assertGRPCCode(t, err, codes.NotFound)
}

func TestHandler_AddReaction_InternalError(t *testing.T) {
	postID := uuid.New().String()
	userID := uuid.New().String()
	svc := services.NewReactionService(&stubPostClient{posts: []*postspb.Post{{PostId: postID}}}, &stubUserClient{userID: userID}, &stubRepo{err: errors.New("db boom")})
	h := transport.NewHandler(svc)

	_, err := h.AddReaction(context.Background(), &reactions.AddReactionRequest{PostId: postID, UserId: userID, ReactionType: reactions.ReactionType_REACTION_TYPE_POOP})
	assertGRPCCode(t, err, codes.Internal)
}

func TestHandler_DeleteReaction_OK(t *testing.T) {
	postID := uuid.New().String()
	userID := uuid.New().String()
	h := newHandler(postID, userID, 0)

	resp, err := h.DeleteReaction(context.Background(), &reactions.DeleteReactionRequest{PostId: postID, UserId: userID, ReactionType: reactions.ReactionType_REACTION_TYPE_LIKE})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.Success {
		t.Fatal("expected success=true")
	}
}

func TestHandler_DeleteReaction_InvalidPostID(t *testing.T) {
	h := newHandler(uuid.New().String(), uuid.New().String(), 0)

	_, err := h.DeleteReaction(context.Background(), &reactions.DeleteReactionRequest{PostId: "bad", UserId: uuid.New().String(), ReactionType: reactions.ReactionType_REACTION_TYPE_LIKE})
	assertGRPCCode(t, err, codes.InvalidArgument)
}

func TestHandler_DeleteReaction_InvalidUserID(t *testing.T) {
	postID := uuid.New().String()
	h := newHandler(postID, uuid.New().String(), 0)

	_, err := h.DeleteReaction(context.Background(), &reactions.DeleteReactionRequest{PostId: postID, UserId: "bad", ReactionType: reactions.ReactionType_REACTION_TYPE_LIKE})
	assertGRPCCode(t, err, codes.InvalidArgument)
}

func TestHandler_DeleteReaction_InvalidReactionType(t *testing.T) {
	postID := uuid.New().String()
	userID := uuid.New().String()
	h := newHandler(postID, userID, 0)

	_, err := h.DeleteReaction(context.Background(), &reactions.DeleteReactionRequest{PostId: postID, UserId: userID, ReactionType: reactions.ReactionType_REACTION_TYPE_UNSPECIFIED})
	assertGRPCCode(t, err, codes.InvalidArgument)
}

func TestHandler_DeleteReaction_PostNotFound(t *testing.T) {
	postID := uuid.New().String()
	userID := uuid.New().String()
	svc := services.NewReactionService(&stubPostClient{posts: nil}, &stubUserClient{userID: userID}, &stubRepo{})
	h := transport.NewHandler(svc)

	_, err := h.DeleteReaction(context.Background(), &reactions.DeleteReactionRequest{PostId: postID, UserId: userID, ReactionType: reactions.ReactionType_REACTION_TYPE_LIKE})
	assertGRPCCode(t, err, codes.NotFound)
}

func TestHandler_DeleteReaction_UserNotFound(t *testing.T) {
	postID := uuid.New().String()
	userID := uuid.New().String()
	svc := services.NewReactionService(&stubPostClient{posts: []*postspb.Post{{PostId: postID}}}, &stubUserClient{userID: ""}, &stubRepo{})
	h := transport.NewHandler(svc)

	_, err := h.DeleteReaction(context.Background(), &reactions.DeleteReactionRequest{PostId: postID, UserId: userID, ReactionType: reactions.ReactionType_REACTION_TYPE_HEART})
	assertGRPCCode(t, err, codes.NotFound)
}

func TestHandler_DeleteReaction_InternalError(t *testing.T) {
	postID := uuid.New().String()
	userID := uuid.New().String()
	svc := services.NewReactionService(&stubPostClient{posts: []*postspb.Post{{PostId: postID}}}, &stubUserClient{userID: userID}, &stubRepo{err: errors.New("db boom")})
	h := transport.NewHandler(svc)

	_, err := h.DeleteReaction(context.Background(), &reactions.DeleteReactionRequest{PostId: postID, UserId: userID, ReactionType: reactions.ReactionType_REACTION_TYPE_FIRE})
	assertGRPCCode(t, err, codes.Internal)
}

func TestHandler_GetReactionsCount_OK(t *testing.T) {
	postID := uuid.New().String()
	h := newHandler(postID, uuid.New().String(), 42)

	resp, err := h.GetReactionsCount(context.Background(), &reactions.GetReactionsCountRequest{PostId: postID, ReactionType: reactions.ReactionType_REACTION_TYPE_HEART})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Count != 42 {
		t.Fatalf("expected 42, got %d", resp.Count)
	}
}

func TestHandler_GetReactionsCount_InvalidPostID(t *testing.T) {
	h := newHandler(uuid.New().String(), uuid.New().String(), 0)

	_, err := h.GetReactionsCount(context.Background(), &reactions.GetReactionsCountRequest{PostId: "oops", ReactionType: reactions.ReactionType_REACTION_TYPE_FIRE})
	assertGRPCCode(t, err, codes.InvalidArgument)
}

func TestHandler_GetReactionsCount_InvalidReactionType(t *testing.T) {
	postID := uuid.New().String()
	h := newHandler(postID, uuid.New().String(), 0)

	_, err := h.GetReactionsCount(context.Background(), &reactions.GetReactionsCountRequest{PostId: postID, ReactionType: reactions.ReactionType_REACTION_TYPE_UNSPECIFIED})
	assertGRPCCode(t, err, codes.InvalidArgument)
}

func TestHandler_GetReactionsCount_PostNotFound(t *testing.T) {
	svc := services.NewReactionService(&stubPostClient{posts: nil}, &stubUserClient{userID: uuid.New().String()}, &stubRepo{})
	h := transport.NewHandler(svc)

	_, err := h.GetReactionsCount(context.Background(), &reactions.GetReactionsCountRequest{PostId: uuid.New().String(), ReactionType: reactions.ReactionType_REACTION_TYPE_LIKE})
	assertGRPCCode(t, err, codes.NotFound)
}

func TestHandler_GetReactionsCount_InternalError(t *testing.T) {
	postID := uuid.New().String()
	svc := services.NewReactionService(&stubPostClient{posts: []*postspb.Post{{PostId: postID}}}, &stubUserClient{userID: uuid.New().String()}, &stubRepo{err: errors.New("db boom")})
	h := transport.NewHandler(svc)

	_, err := h.GetReactionsCount(context.Background(), &reactions.GetReactionsCountRequest{PostId: postID, ReactionType: reactions.ReactionType_REACTION_TYPE_LIKE})
	assertGRPCCode(t, err, codes.Internal)
}

func assertGRPCCode(t *testing.T, err error, expected codes.Code) {
	t.Helper()

	if err == nil {
		t.Fatalf("expected error with code %s, got nil", expected)
	}

	st, ok := status.FromError(err)
	if !ok {
		t.Fatalf("expected gRPC status error, got: %v", err)
	}

	if st.Code() != expected {
		t.Fatalf("expected code %s, got %s: %v", expected, st.Code(), err)
	}
}
