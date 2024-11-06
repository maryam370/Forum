package sqlite
import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	//"errors"
	"session-db/internal/models"
)

type UserModel struct {
	DB *sql.DB
}

func (m *UserModel) Find(id int) (models.User, error) {
	var u models.User
	stmt := "SELECT id,name,email,password FROM users WHERE id= ?"
	row := m.DB.QueryRow(stmt, id)
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Password)
	if err != nil {
		return models.User{}, err
	}
	return u, nil
}

func (m *UserModel) Authenticate(email, password string) (int, string, error) {
	var id int
	var PWDhashed string

	// Retrieve hashed password from database
	stmt := `SELECT id, password FROM users WHERE email=?`
	row := m.DB.QueryRow(stmt, email)
	err := row.Scan(&id, &PWDhashed)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, "Incorrect password/email", nil
		}
		return 0, "", err
	}

	// Check password
	err, hashed := hashPassword(password)
	if err != nil {
		return 0, "", err
	}
	if PWDhashed != hashed {
		return 0, "Incorrect password/email", nil
	}

	return id, "", nil
}



func (m *UserModel) Insert(name, email, password string) error {
	err, hashed := hashPassword(password)
	if err != nil {
		return err
	}
	stmt := `INSERT INTO users (name,email, password)
	VALUES (?, ?, ?)`
	_, err = m.DB.Exec(stmt, name, email, hashed)
	if err != nil {
		return err
	}
	return nil
}

func hashPassword(password string) (error, string) {
	// Create a SHA-256 hash object
	hash := sha256.New()

	// Write the password to the hash object
	_, err := hash.Write([]byte(password))
	if err != nil {

		return err, ""
	}

	// Get the hashed bytes
	hashedBytes := hash.Sum(nil)

	// Convert the hashed bytes to a hex string
	hashedString := hex.EncodeToString(hashedBytes)

	return nil, hashedString
}