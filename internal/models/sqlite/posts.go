package sqlite

import (
	"database/sql"
	"session-db/internal/models"
)

type PostModel struct {
	DB *sql.DB
}

// Adjusted Insert method in PostModel
/*the Insert method now accepts userID as a parameter
and store it in the user_id column of the posts table.*/
func (m *PostModel) Insert(title, content string, userID int) error {
	stmt := `INSERT INTO posts (title, content, user_id, createdAt) VALUES (?, ?, ?, datetime('now'))`
	_, err := m.DB.Exec(stmt, title, content, userID)
	if err != nil {
		return err
	}
	return nil
}

func (m *PostModel) All() ([]models.Post, error) {
	stmt := `SELECT id, title, content, createdAt FROM posts ORDER BY id DESC`
	rows, err := m.DB.Query(stmt)
	if err != nil {
		return nil, err
	}
	posts := []models.Post{}
	for rows.Next() {
		p := models.Post{}
		err := rows.Scan(&p.ID, &p.Title, &p.Content, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}
	// fmt.Println(posts)
	return posts, nil
}
