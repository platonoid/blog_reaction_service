package repositories

import (
	"blogreactionservice/internal/models"
	"context"
	"database/sql"

	"github.com/google/uuid"
)

type PostReactionDataRepository struct {
	db *sql.DB
}

func NewPostReactionDataRepository(db *sql.DB) *PostReactionDataRepository {
	return &PostReactionDataRepository{
		db: db,
	}
}

func (r *PostReactionDataRepository) IncrementReaction(ctx context.Context, postID uuid.UUID, userID uuid.UUID, reactionType models.ReactionType) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	insertUserReactionQuery := `
		INSERT INTO post_user_reactions (id, post_id, user_id, reaction_type)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (post_id, user_id, reaction_type)
		DO NOTHING
	`

	result, err := tx.ExecContext(ctx, insertUserReactionQuery, uuid.New(), postID, userID, string(reactionType))
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return tx.Commit()
	}

	incrementCounterQuery := `
		INSERT INTO post_reaction_counters (id, post_id, reaction_type, reactions_count)
		VALUES ($1, $2, $3, 1)
		ON CONFLICT (post_id, reaction_type)
		DO UPDATE SET reactions_count = post_reaction_counters.reactions_count + 1
	`

	_, err = tx.ExecContext(ctx, incrementCounterQuery, uuid.New(), postID, string(reactionType))
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *PostReactionDataRepository) DecrementReaction(ctx context.Context, postID uuid.UUID, userID uuid.UUID, reactionType models.ReactionType) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	deleteUserReactionQuery := `
		DELETE FROM post_user_reactions
		WHERE post_id = $1
		  AND user_id = $2
		  AND reaction_type = $3
	`

	result, err := tx.ExecContext(ctx, deleteUserReactionQuery, postID, userID, string(reactionType))
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return tx.Commit()
	}

	decrementCounterQuery := `
		UPDATE post_reaction_counters
		SET reactions_count = reactions_count - 1
		WHERE post_id = $1
		  AND reaction_type = $2
		  AND reactions_count > 0
	`

	_, err = tx.ExecContext(ctx, decrementCounterQuery, postID, string(reactionType))
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *PostReactionDataRepository) GetReactionsCount(ctx context.Context, postID uuid.UUID, reactionType models.ReactionType) (uint64, error) {
	query := `
		SELECT reactions_count
		FROM post_reaction_counters
		WHERE post_id = $1
		  AND reaction_type = $2
	`

	var count int64

	err := r.db.QueryRowContext(ctx, query, postID, string(reactionType)).Scan(&count)
	if err == sql.ErrNoRows {
		return 0, nil
	}

	if err != nil {
		return 0, err
	}

	return uint64(count), nil
}
