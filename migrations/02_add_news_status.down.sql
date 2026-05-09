-- 回滚顺序与创建顺序相反
-- 1. 先删除索引（依赖于列）
DROP INDEX IF EXISTS news_status_idx;

-- 2. 删除 CHECK 约束
ALTER TABLE news DROP CONSTRAINT IF EXISTS chk_news_status;

-- 3. 最后删除 status 列
ALTER TABLE news DROP COLUMN IF EXISTS status;

-- 回滚说明：
-- - 索引必须在列之前删除，因为索引依赖于列
-- - 约束也必须在列之前删除，因为约束绑定在列上
-- - 删除列后，相关的默认值、NOT NULL 约束会一并移除
