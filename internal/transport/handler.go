package transport

import (
	"blogreactionservice/internal/models"
	"blogreactionservice/internal/services"
	"blogreactionservice/protos/reactions"
	"context"
	"errors"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Handler struct {
	reactions.UnimplementedReactionServiceServer

	reactionService *services.ReactionService
}

func NewHandler(reactionService *services.ReactionService) *Handler {
	return &Handler{reactionService: reactionService}
}

func (h *Handler) AddReaction(ctx context.Context, req *reactions.AddReactionRequest) (*reactions.AddReactionResponse, error) {
	postID, err := uuid.Parse(req.GetPostId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid post_id")
	}

	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}

	reactionType, err := mapProtoReactionType(req.GetReactionType())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid reaction_type")
	}

	err = h.reactionService.AddReaction(ctx, postID, userID, reactionType)
	if errors.Is(err, services.ErrInvalidReactionType) {
		return nil, status.Error(codes.InvalidArgument, "invalid reaction_type")
	}
	if errors.Is(err, services.ErrPostNotFound) {
		return nil, status.Error(codes.NotFound, "post not found")
	}
	if errors.Is(err, services.ErrUserNotFound) {
		return nil, status.Error(codes.NotFound, "user not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &reactions.AddReactionResponse{Success: true}, nil
}

func (h *Handler) DeleteReaction(ctx context.Context, req *reactions.DeleteReactionRequest) (*reactions.DeleteReactionResponse, error) {
	postID, err := uuid.Parse(req.GetPostId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid post_id")
	}

	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}

	reactionType, err := mapProtoReactionType(req.GetReactionType())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid reaction_type")
	}

	err = h.reactionService.DeleteReaction(ctx, postID, userID, reactionType)
	if errors.Is(err, services.ErrInvalidReactionType) {
		return nil, status.Error(codes.InvalidArgument, "invalid reaction_type")
	}
	if errors.Is(err, services.ErrPostNotFound) {
		return nil, status.Error(codes.NotFound, "post not found")
	}
	if errors.Is(err, services.ErrUserNotFound) {
		return nil, status.Error(codes.NotFound, "user not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &reactions.DeleteReactionResponse{Success: true}, nil
}

func (h *Handler) GetReactionsCount(ctx context.Context, req *reactions.GetReactionsCountRequest) (*reactions.GetReactionsCountResponse, error) {
	postID, err := uuid.Parse(req.GetPostId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid post_id")
	}

	reactionType, err := mapProtoReactionType(req.GetReactionType())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid reaction_type")
	}

	count, err := h.reactionService.GetReactionsCount(ctx, postID, reactionType)
	if errors.Is(err, services.ErrInvalidReactionType) {
		return nil, status.Error(codes.InvalidArgument, "invalid reaction_type")
	}
	if errors.Is(err, services.ErrPostNotFound) {
		return nil, status.Error(codes.NotFound, "post not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &reactions.GetReactionsCountResponse{Count: count}, nil
}

func mapProtoReactionType(reactionType reactions.ReactionType) (models.ReactionType, error) {
	switch reactionType {
	case reactions.ReactionType_REACTION_TYPE_LIKE:
		return models.ReactionTypeLike, nil
	case reactions.ReactionType_REACTION_TYPE_DISLIKE:
		return models.ReactionTypeDislike, nil
	case reactions.ReactionType_REACTION_TYPE_HEART:
		return models.ReactionTypeHeart, nil
	case reactions.ReactionType_REACTION_TYPE_FIRE:
		return models.ReactionTypeFire, nil
	case reactions.ReactionType_REACTION_TYPE_POOP:
		return models.ReactionTypeGovno, nil
	default:
		return "", services.ErrInvalidReactionType
	}
}
