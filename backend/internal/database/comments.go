package database

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/models"
)

// GetAllComments returns every comment with post_id as specified postID
// i.e. All comments of that particular post
func (s *Store) GetAllComments(postID int) ([]models.Comment, error) {
	comments := []models.Comment{}
	query := `SELECT 
				comment_id, 
				post_id, 
				created_by,
				user_name,
				content,
				comments.created_at,
				updated_at
			FROM comments
			INNER JOIN users
				ON created_by = user_id
			WHERE post_id = $1
			ORDER BY comments.created_at`

	rows, err := s.db.Query(query, postID)
	if err != nil {
		return nil, fmt.Errorf("obtain query: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		var c models.Comment

		err := rows.Scan(&c.ID, &c.Post, &c.CreatedBy, &c.CreatorName, &c.Content, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("formatting data to model.Comment: %w", err)
		}

		comments = append(comments, c)
	}

	// Error arising from iteration
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating through rows: %w", err)
	}

	return comments, nil
}

// ErrCommentNotFound returned when there is no comment at given commentID
var ErrCommentNotFound = errors.New("no such comment exists")

// GetCommentByID returns the respective Comment for a given commentID
func (s *Store) GetCommentByID(commentID int) (models.Comment, error) {
	query := `SELECT 
				comment_id, 
				post_id, 
				created_by,
				user_name,
				content,
				comments.created_at,
				updated_at
			FROM comments
			INNER JOIN users
				ON created_by = user_id
			WHERE comment_id = $1`

	row := s.db.QueryRow(query, commentID)

	var c models.Comment

	err := row.Scan(&c.ID, &c.Post, &c.CreatedBy, &c.CreatorName, &c.Content, &c.CreatedAt, &c.UpdatedAt)

	if err != nil {
		// Isolate case where no match for ID
		if errors.Is(err, sql.ErrNoRows) {
			return models.Comment{}, ErrCommentNotFound
		}

		// Other server/database errors
		return models.Comment{}, fmt.Errorf("querying for and scanning topic: %w", err)
	}

	return c, nil
}

// AddNewComment returns the commentID of the new comment formed from the values of m
func (s *Store) AddNewComment(m models.CreateCommentRequest, userID int) (int, error) {
	query := `INSERT INTO comments
				(post_id, created_by, content)
				VALUES ($1,$2,$3)
				RETURNING comment_id`

	commentRow := s.db.QueryRow(query, m.Post, userID, m.Content)

	var commentID int
	if err := commentRow.Scan(&commentID); err != nil {

		var pgErr *pgconn.PgError
		// No post to store comment into
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.ForeignKeyViolation {
			return 0, ErrPostNotFound
		}
		return 0, fmt.Errorf("inserting comment: %w", err)
	}

	return commentID, nil
}

// UpdateComment replaces the content of the comment at commentID
func (s *Store) UpdateComment(commentID int, content string) error {
	query := `UPDATE comments
				SET content = $1,
					updated_at = now()
				WHERE comment_id = $2`

	res, err := s.db.Exec(query, content, commentID)
	if err != nil {
		return fmt.Errorf("update comment content: %w", err)
	}

	return checkRowsAffected(res, ErrCommentNotFound)
}

// DeleteComment deletes a post of given commentID from database
func (s *Store) DeleteComment(commentID int) error {
	query := `DELETE FROM comments WHERE comment_id = $1`

	res, err := s.db.Exec(query, commentID)

	if err != nil {
		return fmt.Errorf("delete comment: %w", err)
	}

	// ensures at least one row affected, if not raise error as query did not work
	return checkRowsAffected(res, ErrCommentNotFound)
}
