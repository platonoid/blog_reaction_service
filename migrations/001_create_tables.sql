CREATE TABLE post_user_reactions (
    id UUID PRIMARY KEY,
    post_id UUID NOT NULL,
    user_id UUID NOT NULL,
    reaction_type VARCHAR(50) NOT NULL,

    UNIQUE (post_id, user_id, reaction_type)
);

CREATE TABLE post_reaction_counters (
    id UUID PRIMARY KEY,
    post_id UUID NOT NULL,
    reaction_type VARCHAR(50) NOT NULL,
    reactions_count BIGINT NOT NULL DEFAULT 0,

    UNIQUE (post_id, reaction_type)
);

CREATE INDEX idx_post_user_reactions_post_id ON post_user_reactions (post_id);
CREATE INDEX idx_post_user_reactions_user_id ON post_user_reactions (user_id);
CREATE INDEX idx_post_reaction_counters_post_id ON post_reaction_counters (post_id);