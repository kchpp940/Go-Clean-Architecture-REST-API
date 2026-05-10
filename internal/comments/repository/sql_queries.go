package repository

const (
	createComment = `INSERT INTO comments (author_id, news_id, parent_id, message, status) 
						VALUES ($1, $2, $3, $4, COALESCE(NULLIF($5, ''), 'pending')) 
						RETURNING *`

	updateComment = `UPDATE comments SET message = $1, updated_at = CURRENT_TIMESTAMP WHERE comment_id = $2 RETURNING *`

	updateCommentStatus = `UPDATE comments SET status = $1, updated_at = CURRENT_TIMESTAMP WHERE comment_id = $2 RETURNING *`

	deleteComment = `DELETE FROM comments WHERE comment_id = $1`

	getCommentByID = `SELECT concat(u.first_name, ' ', u.last_name) as author, u.avatar as avatar_url, 
							c.message, c.likes, c.updated_at, c.author_id, c.comment_id, c.parent_id, c.status
						FROM comments c
        				LEFT JOIN users u on c.author_id = u.user_id
						WHERE c.comment_id = $1`

	getCommentBaseByID = `SELECT c.comment_id, c.author_id, c.parent_id, c.news_id, c.status
							FROM comments c
							WHERE c.comment_id = $1`

	publicCommentsCountByNewsID = `SELECT COUNT(comment_id) FROM comments 
									WHERE news_id = $1 AND parent_id IS NULL AND status = 'approved'`

	publicRootCommentsByNewsID = `SELECT concat(u.first_name, ' ', u.last_name) as author, u.avatar as avatar_url, 
									c.message, c.likes, c.updated_at, c.author_id, c.comment_id, c.parent_id, c.status
								FROM comments c
        						LEFT JOIN users u on c.author_id = u.user_id
        						WHERE c.news_id = $1 AND c.parent_id IS NULL AND c.status = 'approved'
								ORDER BY c.updated_at OFFSET $2 LIMIT $3`

	publicRepliesByParentIDs = `SELECT concat(u.first_name, ' ', u.last_name) as author, u.avatar as avatar_url, 
									c.message, c.likes, c.updated_at, c.author_id, c.comment_id, c.parent_id, c.status
								FROM comments c
        						LEFT JOIN users u on c.author_id = u.user_id
        						WHERE c.parent_id = ANY($1) AND c.status = 'approved'`

	commentsByAuthorCount = `SELECT COUNT(comment_id) FROM comments WHERE author_id = $1 AND parent_id IS NULL`

	rootCommentsByAuthor = `SELECT concat(u.first_name, ' ', u.last_name) as author, u.avatar as avatar_url, 
								c.message, c.likes, c.updated_at, c.author_id, c.comment_id, c.parent_id, c.status
							FROM comments c
        					LEFT JOIN users u on c.author_id = u.user_id
        					WHERE c.author_id = $1 AND c.parent_id IS NULL
							ORDER BY c.updated_at DESC OFFSET $2 LIMIT $3`

	repliesByAuthorParentIDs = `SELECT concat(u.first_name, ' ', u.last_name) as author, u.avatar as avatar_url, 
									c.message, c.likes, c.updated_at, c.author_id, c.comment_id, c.parent_id, c.status
								FROM comments c
        						LEFT JOIN users u on c.author_id = u.user_id
        						WHERE c.parent_id = ANY($1) AND c.author_id = $2`

	allRepliesByParentIDs = `SELECT concat(u.first_name, ' ', u.last_name) as author, u.avatar as avatar_url, 
								c.message, c.likes, c.updated_at, c.author_id, c.comment_id, c.parent_id, c.status
							FROM comments c
        					LEFT JOIN users u on c.author_id = u.user_id
        					WHERE c.parent_id = ANY($1)`
)
