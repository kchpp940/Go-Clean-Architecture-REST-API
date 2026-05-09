-- 第一步：添加 status 列（允许 NULL，先不设默认值）
ALTER TABLE news ADD COLUMN status VARCHAR(20);

-- 第二步：将已有数据更新为 published（确保现有新闻保持公开可见）
UPDATE news SET status = 'published' WHERE status IS NULL;

-- 第三步：设置 NOT NULL 约束
ALTER TABLE news ALTER COLUMN status SET NOT NULL;

-- 第四步：为新建记录设置默认值为 draft
ALTER TABLE news ALTER COLUMN status SET DEFAULT 'draft';

-- 第五步：添加 CHECK 约束确保只有 draft 或 published
ALTER TABLE news ADD CONSTRAINT chk_news_status CHECK (status IN ('draft', 'published'));

-- 第六步：为 status 字段创建索引
CREATE INDEX IF NOT EXISTS news_status_idx ON news (status);
