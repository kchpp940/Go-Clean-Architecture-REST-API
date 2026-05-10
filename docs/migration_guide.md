# 数据库迁移工程化规范指南

## 1. 概述

本指南旨在规范数据库迁移（Database Migrations）的开发流程，确保迁移的安全性、可维护性和可回滚性。通过统一的命名规范、执行策略和校验机制，防止常见的迁移问题。

## 2. 命名规范与版本兼容

### 2.1 重要：不要重命名已存在的迁移文件

**⚠️ 风险警告：** 已存在的迁移文件（可能已在数据库的 `schema_migrations` 表中记录版本号）**绝对不能重命名**。

- `golang-migrate` 使用文件名中的版本号（前缀数字部分）作为 `schema_migrations` 表的主键
- 如果文件名改变，migrate 会认为这是一个**新的迁移**，可能导致：
  - 重复执行已应用的迁移（破坏数据）
  - 版本号不匹配，无法正确回滚
  - 数据库状态不一致

### 2.2 支持两种命名格式

为了兼容历史迁移和规范未来迁移，lint 工具支持两种命名格式：

**格式一：遗留格式（仅限现有文件）**
```
N_描述性名称.{up,down}.sql
```
- N：正整数
- 示例：`01_create_initial_tables.up.sql`

**格式二：新规范格式（所有新建迁移必须使用）**
```
YYYYMMDDHHMMSS_描述性名称.{up,down}.sql
```
- 14位时间戳：年4位 + 月2位 + 日2位 + 时2位 + 分2位 + 秒2位
- 示例：`20260510143000_add_email_to_users.up.sql`

### 2.3 新旧策略总结

| 场景 | 策略 | 说明 |
|------|------|------|
| 现有迁移文件 | **保持不变** | 不要修改已存在的文件名 |
| 新建迁移文件 | **必须使用 14 位时间戳** | 避免多人开发时的版本冲突 |
| lint 检查 | **同时支持两种格式** | 不强制重命名现有文件 |

### 2.4 组成部分

1. **版本前缀**
   - 遗留格式：正整数（如 `01`, `02`）
   - 新格式：14位时间戳（如 `20260510143000`）
   - 用途：确保迁移的执行顺序

2. **描述性名称**（下划线分隔）
   - 使用小写字母和下划线
   - 清晰描述迁移的目的
   - 示例：`create_users_table`、`add_email_to_users`

3. **方向后缀**
   - `.up.sql`：执行迁移
   - `.down.sql`：回滚迁移

### 2.5 命名示例

✅ 正确（新建迁移）：
```
20260510143000_add_email_to_users.up.sql
20260510143000_add_email_to_users.down.sql
20260511091500_add_status_column_to_news.up.sql
20260511091500_add_status_column_to_news.down.sql
```

✅ 正确（现有迁移，保持不变）：
```
01_create_initial_tables.up.sql
01_create_initial_tables.down.sql
02_add_news_status.up.sql
02_add_news_status.down.sql
```

❌ 错误：
```
2026-05-10_create_table.up.sql   # 使用连字符
CreateUsersTable.up.sql          # 使用驼峰命名
users_table.sql                  # 缺少版本前缀和方向后缀
```

## 3. 迁移编写规范

### 3.1 基本原则

1. **幂等性**：迁移应该可以安全地重复执行（使用 `IF EXISTS`、`IF NOT EXISTS`）
2. **可回滚性**：每个 `.up.sql` 必须有对应的 `.down.sql`
3. **事务安全性**：考虑迁移在事务中的行为

### 3.2 添加新列的安全策略

当向已有数据表添加 NOT NULL 列时，必须遵循以下三步策略，以避免破坏历史数据：

**❌ 错误做法**：
```sql
-- 直接添加 NOT NULL 带默认值（可能导致历史数据问题）
ALTER TABLE news ADD COLUMN status VARCHAR(20) NOT NULL DEFAULT 'draft';
```

**✅ 正确做法**：
```sql
-- 第一步：添加可空列
ALTER TABLE news ADD COLUMN status VARCHAR(20);

-- 第二步：更新已有数据（设置合理的历史值）
UPDATE news SET status = 'published' WHERE status IS NULL;

-- 第三步：设置 NOT NULL 约束
ALTER TABLE news ALTER COLUMN status SET NOT NULL;

-- 第四步：为新记录设置默认值
ALTER TABLE news ALTER COLUMN status SET DEFAULT 'draft';
```

### 3.3 危险操作清单与显式标记规则

以下操作被视为危险操作，需要特别审查。在严格模式下，高风险操作**必须**添加显式的风险接受注释才能通过检查。

#### 高风险操作（必须显式标记）

| 操作 | 风险等级 | 必需的注释标记 | 说明 |
|------|----------|----------------|------|
| `DROP TABLE`（无 IF EXISTS） | 🔴 高 | `-- MIGRATION_RISK_ACCEPTED: DROP_TABLE` | 永久删除表和所有数据 |
| `DROP COLUMN`（无 IF EXISTS） | 🔴 高 | `-- MIGRATION_RISK_ACCEPTED: DROP_COLUMN` | 永久删除列数据 |
| `TRUNCATE TABLE` | 🔴 高 | `-- MIGRATION_RISK_ACCEPTED: TRUNCATE` | 立即清空表数据 |
| `ADD COLUMN ... NOT NULL DEFAULT` | 🔴 高 | `-- MIGRATION_RISK_ACCEPTED: NOT_NULL_DEFAULT` | 直接添加 NOT NULL DEFAULT 可能破坏历史数据 |

#### 中风险操作（警告，不强制标记）

| 操作 | 风险等级 | 说明 |
|------|----------|------|
| `ALTER COLUMN TYPE` | 🟡 中 | 可能导致数据截断或转换错误 |
| `ALTER COLUMN SET DEFAULT` | 🟡 中 | 可能影响查询结果的向后兼容性 |
| `CREATE INDEX CONCURRENTLY` | 🟡 中 | 不能在事务中运行 |

#### 显式标记示例

如果确实需要执行高风险操作，在文件开头添加注释：

```sql
-- MIGRATION_RISK_ACCEPTED: DROP_TABLE
-- 原因：废弃的旧表，不再需要保留
DROP TABLE old_unused_table;
```

可以同时接受多种风险：

```sql
-- MIGRATION_RISK_ACCEPTED: DROP_COLUMN
-- MIGRATION_RISK_ACCEPTED: NOT_NULL_DEFAULT
```

**注意**：`IF EXISTS` 形式的 DROP 操作不需要显式标记，因为它们是幂等的：
- `DROP TABLE IF EXISTS xxx` ✅ 不需要标记
- `ALTER TABLE xxx DROP COLUMN IF EXISTS yyy` ✅ 不需要标记

### 3.4 回滚策略

每个 `.up.sql` 必须有对应的 `.down.sql`，回滚操作应遵循：

1. **逆向顺序**：回滚操作顺序应与创建顺序相反
2. **依赖处理**：先删除依赖项（索引、约束），再删除主体
3. **幂等性**：回滚操作也应该使用 `IF EXISTS`

**示例**：
```sql
-- up.sql
CREATE TABLE users (
    user_id UUID PRIMARY KEY,
    name VARCHAR(100) NOT NULL
);

CREATE INDEX idx_users_name ON users (name);

-- down.sql（正确的回滚顺序）
DROP INDEX IF EXISTS idx_users_name;
DROP TABLE IF EXISTS users;
```

## 4. 工作流程

### 4.1 创建新迁移

使用 Makefile 命令创建新的迁移文件：

```bash
make migrate_create name=描述性名称
```

或者使用 migrate 命令：

```bash
migrate create -ext sql -dir migrations -seq -format "20060102150405" 描述性名称
```

### 4.2 本地测试迁移

```bash
# 执行所有迁移
make migrate_up

# 回滚一个版本
make migrate_down

# 查看当前版本
make migrate_status
```

### 4.3 提交前校验

在提交代码前，必须运行迁移校验：

```bash
# 非严格模式（警告不阻止提交）
make migrate_lint

# 严格模式（所有警告视为错误）
make migrate_lint_strict
```

## 5. 自动化校验

### 5.1 Git Hooks

项目提供了 Git pre-commit hook，会在提交时自动检查迁移文件：

**安装 hooks**：
```bash
make setup-hooks
```

**工作原理**：
- 检测 `migrations/` 目录是否有变更
- 如果有变更，自动运行 `migrate_lint`
- 检查失败时阻止提交（可使用 `--no-verify` 跳过）

### 5.2 CI/CD 集成

CI 流程中包含以下迁移检查：

1. **Migration Lint**：使用自定义工具检查文件规范和危险操作
2. **命名规范检查**：验证文件命名格式
3. **版本顺序检查**：确保版本号递增
4. **单元测试**：运行迁移相关的验证测试

## 6. 校验工具详解

### 6.1 检查项目

`migration-lint` 工具执行以下检查：

| 检查项 | 说明 | 错误级别 |
|--------|------|----------|
| 命名格式 | 验证是否符合 `YYYYMMDDHHMMSS_xxx.{up,down}.sql` | ERROR |
| up/down 配对 | 确保每个 up 文件有对应的 down 文件 | ERROR |
| 版本重复 | 检测重复的版本号 | ERROR |
| Git 追踪 | 确保所有迁移文件都已纳入版本控制 | ERROR |
| DROP TABLE（非 IF EXISTS） | 危险的表删除操作（仅检查 up 文件） | ERROR |
| DROP COLUMN（非 IF EXISTS） | 危险的列删除操作（仅检查 up 文件） | ERROR |
| TRUNCATE | 清空表操作 | ERROR |
| 不安全的 NOT NULL DEFAULT | 直接添加 NOT NULL 带默认值 | WARNING |
| ALTER COLUMN TYPE | 修改列类型 | WARNING |
| CONCURRENTLY 操作 | 并发索引创建 | WARNING |

### 6.2 工具使用

```bash
# 基本用法
go run ./cmd/migration-lint/

# 指定目录
go run ./cmd/migration-lint/ -dir ./migrations

# 非严格模式
go run ./cmd/migration-lint/ -strict=false

# 跳过 Git 检查
go run ./cmd/migration-lint/ -git-check=false

# 查看帮助
go run ./cmd/migration-lint/ -h
```

## 7. 常见问题与解决方案

### 7.1 版本冲突

**问题**：多人同时开发，创建了相同版本号的迁移

**解决方案**：
- 使用时间戳命名（精确到秒），大幅降低冲突概率
- 如果仍发生冲突，重新创建使用新时间戳的迁移

### 7.2 已执行的迁移需要修改

**问题**：已执行的迁移存在错误

**解决方案**：
- **不要修改已提交的迁移文件**
- 创建新的迁移来修复问题
- 如果必须修改，确保所有环境都回滚后再修改

### 7.3 大表迁移

**问题**：大表的 ALTER 操作可能导致长时间锁表

**解决方案**：
- 考虑使用 `CREATE INDEX CONCURRENTLY`（注意不能在事务中）
- 评估使用在线 schema 变更工具
- 在低峰时段执行
- 提前在测试环境验证

### 7.4 数据迁移与 schema 迁移混合

**问题**：迁移同时包含 schema 变更和大量数据更新

**解决方案**：
- 分离 schema 迁移和数据迁移
- 数据迁移应使用独立的脚本或应用代码
- 考虑分批次处理大量数据

## 8. 最佳实践清单

- [ ] 所有迁移都有 up/down 配对
- [ ] 文件命名使用 14 位时间戳前缀
- [ ] 添加 NOT NULL 列时使用三步策略
- [ ] 回滚操作顺序正确
- [ ] 危险操作已添加注释说明
- [ ] 提交前运行 `make migrate_lint`
- [ ] 迁移文件已纳入 Git
- [ ] 在测试环境验证过迁移和回滚
- [ ] 大表迁移考虑了性能影响

## 9. 相关文件

- `cmd/migration-lint/main.go` - 迁移校验工具
- `scripts/git/hooks/pre-commit` - Git 提交钩子
- `scripts/git/setup-hooks.sh` - Hooks 安装脚本
- `Makefile` - 包含便捷的 migration 命令
- `.github/workflows/ci.yml` - CI 中的迁移检查配置
