package servicetests

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc"

	"blogreactionservice/internal/models"
	"blogreactionservice/internal/services"
	postspb "blogreactionservice/protos/posts"
	userspb "blogreactionservice/protos/users"
)

type mockPostClient struct {
	queryPostsFn func(ctx context.Context, req *postspb.QueryPostsRequest) (*postspb.QueryPostsResponse, error)
}

func (m *mockPostClient) QueryPosts(ctx context.Context, in *postspb.QueryPostsRequest, _ ...grpc.CallOption) (*postspb.QueryPostsResponse, error) {
	return m.queryPostsFn(ctx, in)
}

func (m *mockPostClient) CreatePost(_ context.Context, _ *postspb.CreatePostRequest, _ ...grpc.CallOption) (*postspb.CreatePostResponse, error) {
	return nil, nil
}

func (m *mockPostClient) UpdatePost(_ context.Context, _ *postspb.UpdatePostRequest, _ ...grpc.CallOption) (*postspb.UpdatePostResponse, error) {
	return nil, nil
}

func (m *mockPostClient) DeletePost(_ context.Context, _ *postspb.DeletePostRequest, _ ...grpc.CallOption) (*postspb.DeletePostResponse, error) {
	return nil, nil
}

type mockUserClient struct {
	findUserByIdFn func(ctx context.Context, req *userspb.FindUserByIdRequest) (*userspb.FindUserByIdResponse, error)
}

func (m *mockUserClient) FindUserById(ctx context.Context, in *userspb.FindUserByIdRequest, _ ...grpc.CallOption) (*userspb.FindUserByIdResponse, error) {
	return m.findUserByIdFn(ctx, in)
}

func (m *mockUserClient) CreateUser(_ context.Context, _ *userspb.CreateUserRequest, _ ...grpc.CallOption) (*userspb.CreateUserResponse, error) {
	return nil, nil
}

type mockRepository struct {
	incrementFn         func(ctx context.Context, postID uuid.UUID, userID uuid.UUID, rt models.ReactionType) error
	decrementFn         func(ctx context.Context, postID uuid.UUID, userID uuid.UUID, rt models.ReactionType) error
	getReactionsCountFn func(ctx context.Context, postID uuid.UUID, rt models.ReactionType) (uint64, error)
}

func (m *mockRepository) IncrementReaction(ctx context.Context, postID uuid.UUID, userID uuid.UUID, rt models.ReactionType) error {
	return m.incrementFn(ctx, postID, userID, rt)
}

func (m *mockRepository) DecrementReaction(ctx context.Context, postID uuid.UUID, userID uuid.UUID, rt models.ReactionType) error {
	return m.decrementFn(ctx, postID, userID, rt)
}

func (m *mockRepository) GetReactionsCount(ctx context.Context, postID uuid.UUID, rt models.ReactionType) (uint64, error) {
	return m.getReactionsCountFn(ctx, postID, rt)
}

func postExists() *mockPostClient {
	return &mockPostClient{queryPostsFn: func(_ context.Context, req *postspb.QueryPostsRequest) (*postspb.QueryPostsResponse, error) {
		return &postspb.QueryPostsResponse{Posts: []*postspb.Post{{PostId: req.PostIds[0]}}}, nil
	}}
}

func postNotFound() *mockPostClient {
	return &mockPostClient{queryPostsFn: func(_ context.Context, _ *postspb.QueryPostsRequest) (*postspb.QueryPostsResponse, error) {
		return &postspb.QueryPostsResponse{Posts: nil}, nil
	}}
}

func postClientErr() *mockPostClient {
	return &mockPostClient{queryPostsFn: func(_ context.Context, _ *postspb.QueryPostsRequest) (*postspb.QueryPostsResponse, error) {
		return nil, errors.New("post service unavailable")
	}}
}

func userExists(userID string) *mockUserClient {
	return &mockUserClient{findUserByIdFn: func(_ context.Context, _ *userspb.FindUserByIdRequest) (*userspb.FindUserByIdResponse, error) {
		return &userspb.FindUserByIdResponse{UserId: userID}, nil
	}}
}

func userNotFound() *mockUserClient {
	return &mockUserClient{findUserByIdFn: func(_ context.Context, _ *userspb.FindUserByIdRequest) (*userspb.FindUserByIdResponse, error) {
		return &userspb.FindUserByIdResponse{UserId: ""}, nil
	}}
}

func userClientErr() *mockUserClient {
	return &mockUserClient{findUserByIdFn: func(_ context.Context, _ *userspb.FindUserByIdRequest) (*userspb.FindUserByIdResponse, error) {
		return nil, errors.New("user service unavailable")
	}}
}

func repoOK() *mockRepository {
	return &mockRepository{
		incrementFn:         func(_ context.Context, _ uuid.UUID, _ uuid.UUID, _ models.ReactionType) error { return nil },
		decrementFn:         func(_ context.Context, _ uuid.UUID, _ uuid.UUID, _ models.ReactionType) error { return nil },
		getReactionsCountFn: func(_ context.Context, _ uuid.UUID, _ models.ReactionType) (uint64, error) { return 5, nil },
	}
}

func TestAddReaction_Success(t *testing.T) {
	userID := uuid.New()
	svc := services.NewReactionService(postExists(), userExists(userID.String()), repoOK())

	err := svc.AddReaction(context.Background(), uuid.New(), userID, models.ReactionTypeLike)
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestAddReaction_InvalidReactionType(t *testing.T) {
	svc := services.NewReactionService(postExists(), userExists(uuid.New().String()), repoOK())

	err := svc.AddReaction(context.Background(), uuid.New(), uuid.New(), models.ReactionType("unknown"))
	if !errors.Is(err, services.ErrInvalidReactionType) {
		t.Fatalf("expected ErrInvalidReactionType, got %v", err)
	}
}

func TestAddReaction_PostNotFound(t *testing.T) {
	svc := services.NewReactionService(postNotFound(), userExists(uuid.New().String()), repoOK())

	err := svc.AddReaction(context.Background(), uuid.New(), uuid.New(), models.ReactionTypeLike)
	if !errors.Is(err, services.ErrPostNotFound) {
		t.Fatalf("expected ErrPostNotFound, got %v", err)
	}
}

func TestAddReaction_PostServiceError(t *testing.T) {
	svc := services.NewReactionService(postClientErr(), userExists(uuid.New().String()), repoOK())

	err := svc.AddReaction(context.Background(), uuid.New(), uuid.New(), models.ReactionTypeLike)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestAddReaction_UserNotFound(t *testing.T) {
	svc := services.NewReactionService(postExists(), userNotFound(), repoOK())

	err := svc.AddReaction(context.Background(), uuid.New(), uuid.New(), models.ReactionTypeLike)
	if !errors.Is(err, services.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

func TestAddReaction_UserServiceError(t *testing.T) {
	svc := services.NewReactionService(postExists(), userClientErr(), repoOK())

	err := svc.AddReaction(context.Background(), uuid.New(), uuid.New(), models.ReactionTypeLike)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestAddReaction_RepoError(t *testing.T) {
	repo := repoOK()
	repo.incrementFn = func(_ context.Context, _ uuid.UUID, _ uuid.UUID, _ models.ReactionType) error {
		return errors.New("db error")
	}

	userID := uuid.New()
	svc := services.NewReactionService(postExists(), userExists(userID.String()), repo)

	err := svc.AddReaction(context.Background(), uuid.New(), userID, models.ReactionTypeHeart)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestDeleteReaction_Success(t *testing.T) {
	userID := uuid.New()
	svc := services.NewReactionService(postExists(), userExists(userID.String()), repoOK())

	err := svc.DeleteReaction(context.Background(), uuid.New(), userID, models.ReactionTypeDislike)
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestDeleteReaction_InvalidReactionType(t *testing.T) {
	svc := services.NewReactionService(postExists(), userExists(uuid.New().String()), repoOK())

	err := svc.DeleteReaction(context.Background(), uuid.New(), uuid.New(), models.ReactionType("bad"))
	if !errors.Is(err, services.ErrInvalidReactionType) {
		t.Fatalf("expected ErrInvalidReactionType, got %v", err)
	}
}

func TestDeleteReaction_PostNotFound(t *testing.T) {
	svc := services.NewReactionService(postNotFound(), userExists(uuid.New().String()), repoOK())

	err := svc.DeleteReaction(context.Background(), uuid.New(), uuid.New(), models.ReactionTypeFire)
	if !errors.Is(err, services.ErrPostNotFound) {
		t.Fatalf("expected ErrPostNotFound, got %v", err)
	}
}

func TestDeleteReaction_UserNotFound(t *testing.T) {
	svc := services.NewReactionService(postExists(), userNotFound(), repoOK())

	err := svc.DeleteReaction(context.Background(), uuid.New(), uuid.New(), models.ReactionTypeFire)
	if !errors.Is(err, services.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

func TestDeleteReaction_RepoError(t *testing.T) {
	repo := repoOK()
	repo.decrementFn = func(_ context.Context, _ uuid.UUID, _ uuid.UUID, _ models.ReactionType) error {
		return errors.New("db error")
	}

	userID := uuid.New()
	svc := services.NewReactionService(postExists(), userExists(userID.String()), repo)

	err := svc.DeleteReaction(context.Background(), uuid.New(), userID, models.ReactionTypeLike)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestGetReactionsCount_Success(t *testing.T) {
	svc := services.NewReactionService(postExists(), userExists(uuid.New().String()), repoOK())

	count, err := svc.GetReactionsCount(context.Background(), uuid.New(), models.ReactionTypeLike)
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if count != 5 {
		t.Fatalf("expected 5, got %d", count)
	}
}

func TestGetReactionsCount_InvalidReactionType(t *testing.T) {
	svc := services.NewReactionService(postExists(), userExists(uuid.New().String()), repoOK())

	_, err := svc.GetReactionsCount(context.Background(), uuid.New(), models.ReactionType("invalid"))
	if !errors.Is(err, services.ErrInvalidReactionType) {
		t.Fatalf("expected ErrInvalidReactionType, got %v", err)
	}
}

func TestGetReactionsCount_PostNotFound(t *testing.T) {
	svc := services.NewReactionService(postNotFound(), userExists(uuid.New().String()), repoOK())

	_, err := svc.GetReactionsCount(context.Background(), uuid.New(), models.ReactionTypeLike)
	if !errors.Is(err, services.ErrPostNotFound) {
		t.Fatalf("expected ErrPostNotFound, got %v", err)
	}
}

func TestGetReactionsCount_ZeroWhenNoRows(t *testing.T) {
	repo := repoOK()
	repo.getReactionsCountFn = func(_ context.Context, _ uuid.UUID, _ models.ReactionType) (uint64, error) {
		return 0, nil
	}

	svc := services.NewReactionService(postExists(), userExists(uuid.New().String()), repo)

	count, err := svc.GetReactionsCount(context.Background(), uuid.New(), models.ReactionTypeGovno)
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if count != 0 {
		t.Fatalf("expected 0, got %d", count)
	}
}
