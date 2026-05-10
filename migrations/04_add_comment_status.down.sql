-- 第一步：删除索引
DROP INDEX IF EXISTS comments_status_idx;

-- 第二步：删除 CHECK 约束
ALTER TABLE comments DROP CONSTRAINT IF EXISTS chk_comments_status;

-- 第三步：删除 status 列
ALTER TABLE comments DROP COLUMN IF EXISTS status;
