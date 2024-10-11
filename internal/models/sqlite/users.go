package sqlite

import (
	"database/sql"
	"session-db/internal/models"
)

type UserModel struct {
	DB *sql.DB
}

func (m *UserModel) All() ([]models.User, error) {
	stmt := "SELECT id, username, PWDhash, created_at FROM users ORDER BY id DESC"
	rows, err := m.DB.Query(stmt)
	if err != nil {
		return nil, err
	}

	users := []models.User{}
	for rows.Next() {
		u := models.User{}
		err := rows.Scan(&u.ID, &u.Name, &u.PWDhash, &u.CreatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}
