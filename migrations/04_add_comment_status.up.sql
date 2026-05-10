ALTER TABLE comments ADD COLUMN status VARCHAR(20);

UPDATE comments SET status = 'approved' WHERE status IS NULL;

ALTER TABLE comments ALTER COLUMN status SET NOT NULL;

ALTER TABLE comments ALTER COLUMN status SET DEFAULT 'pending';

ALTER TABLE comments ADD CONSTRAINT chk_comment_status CHECK (status IN ('pending', 'approved', 'rejected'));

CREATE INDEX IF NOT EXISTS comments_status_idx ON comments (status);
