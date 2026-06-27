package services

import (
	"blogreactionservice/internal/models"
	postspb "blogreactionservice/protos/posts"
	userspb "blogreactionservice/protos/users"
	"context"
	"errors"

	"github.com/google/uuid"
	"google.golang.org/grpc"
)

var (
	ErrPostNotFound        = errors.New("post not found")
	ErrUserNotFound        = errors.New("user not found")
	ErrInvalidReactionType = errors.New("invalid reaction type")
)

type PostReactionsDataRepository interface {
	IncrementReaction(ctx context.Context, postID uuid.UUID, userID uuid.UUID, reactionType models.ReactionType) error
	DecrementReaction(ctx context.Context, postID uuid.UUID, userID uuid.UUID, reactionType models.ReactionType) error
	GetReactionsCount(ctx context.Context, postID uuid.UUID, reactionType models.ReactionType) (uint64, error)
}

type PostClient interface {
	QueryPosts(ctx context.Context, in *postspb.QueryPostsRequest, opts ...grpc.CallOption) (*postspb.QueryPostsResponse, error)
	CreatePost(ctx context.Context, in *postspb.CreatePostRequest, opts ...grpc.CallOption) (*postspb.CreatePostResponse, error)
	UpdatePost(ctx context.Context, in *postspb.UpdatePostRequest, opts ...grpc.CallOption) (*postspb.UpdatePostResponse, error)
	DeletePost(ctx context.Context, in *postspb.DeletePostRequest, opts ...grpc.CallOption) (*postspb.DeletePostResponse, error)
}

type UserClient interface {
	FindUserById(ctx context.Context, in *userspb.FindUserByIdRequest, opts ...grpc.CallOption) (*userspb.FindUserByIdResponse, error)
	CreateUser(ctx context.Context, in *userspb.CreateUserRequest, opts ...grpc.CallOption) (*userspb.CreateUserResponse, error)
}

type ReactionService struct {
	postClient                  PostClient
	userClient                  UserClient
	postReactionsDataRepository PostReactionsDataRepository
}

func NewReactionService(postClient PostClient, userClient UserClient, postReactionsDataRepository PostReactionsDataRepository) *ReactionService {
	return &ReactionService{
		postClient:                  postClient,
		userClient:                  userClient,
		postReactionsDataRepository: postReactionsDataRepository,
	}
}

func (s *ReactionService) AddReaction(ctx context.Context, postID uuid.UUID, userID uuid.UUID, reactionType models.ReactionType) error {
	if !reactionType.IsValid() {
		return ErrInvalidReactionType
	}

	postResp, err := s.postClient.QueryPosts(ctx, &postspb.QueryPostsRequest{
		PostIds: []string{postID.String()},
	})
	if err != nil {
		return err
	}
	if len(postResp.GetPosts()) == 0 {
		return ErrPostNotFound
	}

	userResp, err := s.userClient.FindUserById(ctx, &userspb.FindUserByIdRequest{
		UserId: userID.String(),
	})
	if err != nil {
		return err
	}
	if userResp == nil || userResp.GetUserId() == "" {
		return ErrUserNotFound
	}

	if err := s.postReactionsDataRepository.IncrementReaction(ctx, postID, userID, reactionType); err != nil {
		return err
	}

	return nil
}

func (s *ReactionService) DeleteReaction(ctx context.Context, postID uuid.UUID, userID uuid.UUID, reactionType models.ReactionType) error {
	if !reactionType.IsValid() {
		return ErrInvalidReactionType
	}

	postResp, err := s.postClient.QueryPosts(ctx, &postspb.QueryPostsRequest{
		PostIds: []string{postID.String()},
	})
	if err != nil {
		return err
	}
	if len(postResp.GetPosts()) == 0 {
		return ErrPostNotFound
	}

	userResp, err := s.userClient.FindUserById(ctx, &userspb.FindUserByIdRequest{
		UserId: userID.String(),
	})
	if err != nil {
		return err
	}
	if userResp == nil || userResp.GetUserId() == "" {
		return ErrUserNotFound
	}

	if err := s.postReactionsDataRepository.DecrementReaction(ctx, postID, userID, reactionType); err != nil {
		return err
	}

	return nil
}

func (s *ReactionService) GetReactionsCount(ctx context.Context, postID uuid.UUID, reactionType models.ReactionType) (uint64, error) {
	if !reactionType.IsValid() {
		return 0, ErrInvalidReactionType
	}

	postResp, err := s.postClient.QueryPosts(ctx, &postspb.QueryPostsRequest{
		PostIds: []string{postID.String()},
	})
	if err != nil {
		return 0, err
	}
	if len(postResp.GetPosts()) == 0 {
		return 0, ErrPostNotFound
	}

	count, err := s.postReactionsDataRepository.GetReactionsCount(ctx, postID, reactionType)
	if err != nil {
		return 0, err
	}

	return count, nil
}
