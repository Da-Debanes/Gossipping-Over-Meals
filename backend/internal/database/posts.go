package database

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/models"
)

// GetAllPosts returns every topic with id as its topic_id
// i.e. All posts of that particular topic
func (s *Store) GetAllPosts(id int) ([]models.PostSimple, error) {
	posts := []models.PostSimple{}
	query := `SELECT 
				post_id, 
				topic_id, 
				restaurant_name,
				created_by,
				user_name,
				created_at,
				area,
				rating
			FROM posts
			INNER JOIN users
				ON created_by = user_id
			WHERE topic_id = $1
			ORDER BY created_at`

	rows, err := s.db.Query(query, id)
	if err != nil {
		return nil, fmt.Errorf("obtain query: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		var p models.PostSimple

		err := rows.Scan(&p.ID, &p.Topic, &p.Name, &p.CreatedBy, &p.CreatorName, &p.CreatedAt, &p.Area, &p.Rating)
		if err != nil {
			return nil, fmt.Errorf("formatting data to model.PostSimple: %w", err)
		}

		posts = append(posts, p)
	}

	// Error arising from iteration
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating through rows: %w", err)
	}

	return posts, nil
}

// ErrPostNotFound returned when there is no post at given ID
var ErrPostNotFound = errors.New("no such post exists")

// GetPostByID returns the respective Post for a given ID
func (s *Store) GetPostByID(id int) (models.Post, error) {
	query := `SELECT 
				post_id,
				topic_id, 
				created_by,
				user_name,
				restaurant_name, 
				created_at,
				rating,
				review,
				area,
				maps_link,
				menu_link,
				updated_at
			FROM posts
			INNER JOIN users
				ON created_by = user_id
			WHERE post_id = $1`

	row := s.db.QueryRow(query, id)

	var p models.Post

	err := row.Scan(&p.ID, &p.Topic, &p.CreatedBy, &p.CreatorName, &p.Name, &p.CreatedAt,
		&p.Rating, &p.Review, &p.Area, &p.MapLink, &p.MenuLink, &p.UpdatedAt)

	if err != nil {
		// Isolate case where no match for ID
		if errors.Is(err, sql.ErrNoRows) {
			return models.Post{}, ErrPostNotFound
		}

		// Other server/database errors
		return models.Post{}, fmt.Errorf("querying for and scanning topic: %w", err)
	}

	return p, nil
}

// AddNewPost returns the ID of the new post formed from the values of m
func (s *Store) AddNewPost(m models.CreatePostRequest, user_id int) (int, error) {
	query := `INSERT INTO posts
				(topic_id, created_by, restaurant_name, rating,
				review, area, maps_link, menu_link)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
				RETURNING post_id`

	postRow := s.db.QueryRow(query, m.Topic, user_id, m.Name, m.Rating,
		m.Review, m.Area, m.MapLink, m.MenuLink)

	var postID int
	if err := postRow.Scan(&postID); err != nil {

		var pgErr *pgconn.PgError
		// No topic to store post into
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.ForeignKeyViolation {
			return 0, ErrTopicNotFound
		}
		return 0, fmt.Errorf("inserting post: %w", err)
	}

	return postID, nil
}

func (s *Store) UpdatePost(m models.UpdatePostRequest, post_id int) error {
	query := `UPDATE posts
				SET rating = $1,
					review = $2,
					area = $3,
					maps_link = $4,
					menu_link = $5,
					updated_at = $6
				WHERE post_id = $7`

	res, err := s.db.Exec(query, m.Rating, m.Review, m.Area,
		m.MapLink, m.MenuLink, time.Now(), post_id)
	if err != nil {
		return fmt.Errorf("update post fields: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return ErrPostNotFound
	}

	return nil
}

// DeletePost deletes a post of given id from database
func (s *Store) DeletePost(id int) error {
	query := `DELETE FROM posts WHERE post_id = $1`

	res, err := s.db.Exec(query, id)

	if err != nil {
		return fmt.Errorf("delete post: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %W", err)
	}
	if rowsAffected == 0 {
		return ErrPostNotFound
	}

	return nil
}
