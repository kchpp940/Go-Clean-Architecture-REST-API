package repository

const (
	createNews = `INSERT INTO news (author_id, title, content, image_url, category, status, created_at) 
					VALUES ($1, $2, $3, NULLIF($4, ''), NULLIF($5, ''), COALESCE(NULLIF($6, ''), 'draft'), now()) 
					RETURNING *`

	updateNews = `UPDATE news 
					SET title = COALESCE(NULLIF($1, ''), title),
						content = COALESCE(NULLIF($2, ''), content), 
					    image_url = COALESCE(NULLIF($3, ''), image_url), 
					    category = COALESCE(NULLIF($4, ''), category), 
					    status = COALESCE(NULLIF($5, ''), status),
					    updated_at = now() 
					WHERE news_id = $6
					RETURNING *`

	getNewsByID = `SELECT n.news_id,
       n.title,
       n.content,
       n.updated_at,
       n.image_url,
       n.category,
       n.status,
       CONCAT(u.first_name, ' ', u.last_name) as author,
       u.user_id as author_id
FROM news n
         LEFT JOIN users u on u.user_id = n.author_id
WHERE news_id = $1`

	deleteNews = `DELETE FROM news WHERE news_id = $1`

	baseCountQuery = `SELECT COUNT(news_id) FROM news WHERE status = 'published'`

	baseListQuery = `SELECT news_id, author_id, title, content, image_url, category, status, updated_at, created_at 
				FROM news 
				WHERE status = 'published'`

	orderByClause = ` ORDER BY created_at DESC, news_id DESC`

	findByTitleCount = `SELECT COUNT(*)
					FROM news
					WHERE status = 'published' AND title ILIKE '%' || $1 || '%'`

	findByTitle = `SELECT news_id, author_id, title, content, image_url, category, status, updated_at, created_at
					FROM news
					WHERE status = 'published' AND title ILIKE '%' || $1 || '%'
					ORDER BY title, created_at, updated_at
					OFFSET $2 LIMIT $3`
)
