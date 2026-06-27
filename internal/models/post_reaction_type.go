package models

import "github.com/google/uuid"

type PostReactionData struct {
	ID            uuid.UUID
	PostID        uuid.UUID
	ReactionType  ReactionType
	ReactionCount uint64
}
