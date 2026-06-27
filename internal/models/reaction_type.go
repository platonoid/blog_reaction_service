package models

type ReactionType string

const (
	ReactionTypeLike    ReactionType = "like"
	ReactionTypeDislike ReactionType = "dislike"
	ReactionTypeHeart   ReactionType = "heart"
	ReactionTypeFire    ReactionType = "fire"
	ReactionTypeGovno   ReactionType = "poop"
)

func (r ReactionType) IsValid() bool {
	switch r {
	case ReactionTypeFire,
		ReactionTypeLike,
		ReactionTypeDislike,
		ReactionTypeHeart,
		ReactionTypeGovno:
		return true

	default:
		return false
	}
}
