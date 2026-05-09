ALTER TABLE comments
    ADD COLUMN parent_id UUID NULL REFERENCES comments (comment_id) ON DELETE CASCADE;

CREATE INDEX IF NOT EXISTS comments_parent_id_idx ON comments (parent_id);
