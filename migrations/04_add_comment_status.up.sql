-- 第一步：添加 status 列（允许 NULL，先不设默认值）
ALTER TABLE comments ADD COLUMN status VARCHAR(20);

-- 第二步：将已有数据更新为 approved（确保现有评论保持公开可见）
UPDATE comments SET status = 'approved' WHERE status IS NULL;

-- 第三步：设置 NOT NULL 约束
ALTER TABLE comments ALTER COLUMN status SET NOT NULL;

-- 第四步：为新建记录设置默认值为 pending
ALTER TABLE comments ALTER COLUMN status SET DEFAULT 'pending';

-- 第五步：添加 CHECK 约束确保只有 pending, approved, rejected
ALTER TABLE comments ADD CONSTRAINT chk_comments_status CHECK (status IN ('pending', 'approved', 'rejected'));

-- 第六步：为 status 字段创建索引
CREATE INDEX IF NOT EXISTS comments_status_idx ON comments (status);
