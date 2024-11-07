package sqlite

import (
	"database/sql"
	"strings"
	"time"
)

type Post struct {
	ID         int
	Title      string
	Content    string
	userID     int
	CreatedAt  time.Time
	Categories []string
}

type PostModel struct {
	DB *sql.DB
}

// Adjusted Insert method in PostModel
/*the Insert method now accepts userID as a parameter
and store it in the user_id column of the posts table.*/
func (m *PostModel) Insert(title, content string, userID int, categories []string) error {
	stmt := `INSERT INTO posts (title, content, user_id, createdAt) VALUES (?, ?, ?, datetime('now'))`
	result, err := m.DB.Exec(stmt, title, content, userID)

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	// Insert each category for the post
	catStmt := `INSERT INTO cat_post (postid, catkey) VALUES (?, ?)`
	for i := 0; i < len(categories); i++ {
		_, err := m.DB.Exec(catStmt, id, categories[i])
		if err != nil {
			return err
		}
	}
	//	m.Insert_Post_Category(id)

	return nil
}

func (m *PostModel) All() ([]Post, error) {
	stmt := `
        SELECT p.id, p.title, p.content, p.createdAt, GROUP_CONCAT(c.catkey) AS categories
        FROM posts AS p
        LEFT JOIN cat_post AS c ON p.id = c.postid
        GROUP BY p.id
		ORDER BY  p.id desc
    `

	rows, err := m.DB.Query(stmt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var post Post
		var categories sql.NullString

		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.CreatedAt, &categories)
		if err != nil {
			return nil, err
		}
		// Check if categories are valid, and split if non-null
		if categories.Valid {
			post.Categories = strings.Split(categories.String, ",")
		} else {
			post.Categories = []string{} // No categories for this post
		}

		posts = append(posts, post)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}
func (m *PostModel) Fetch_Post_category(category string, myposts string, userID int) ([]Post, error) {
	var stmt string
	var args []interface{}

	// Base query that selects posts with their categories
	baseQuery := `
		SELECT p.id, p.title, p.content, p.createdAt, GROUP_CONCAT(c.catkey) AS categories
		FROM posts AS p
		LEFT JOIN cat_post AS c ON p.id = c.postid
		GROUP BY p.id
	`

	// Handling query for "myposts" and category conditions
	if myposts == "on" {

		if category == "All" {
			// User wants to see all posts they created, regardless of category
			stmt = baseQuery + ` HAVING p.user_id = ? ORDER BY p.id DESC`
			args = append(args, userID)
		} else {
			// User wants to see their posts filtered by a specific category
			stmt = baseQuery + ` HAVING GROUP_CONCAT(c.catkey) LIKE ? AND p.user_id = ? ORDER BY p.id DESC`
			args = append(args, "%"+category+"%", userID)
		}
	} else {
		// When myposts is "off", show posts filtered by category
		if category == "All" {
			// Show all posts without filtering by category or user
			stmt = baseQuery + ` ORDER BY p.id DESC`
		} else {
			// Filter posts by the category
			stmt = baseQuery + ` HAVING GROUP_CONCAT(c.catkey) LIKE ? ORDER BY p.id DESC`
			args = append(args, "%"+category+"%")
		}
	}

	// Execute the query
	rows, err := m.DB.Query(stmt, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Collect the posts
	var posts []Post
	for rows.Next() {
		var post Post
		var categories sql.NullString

		// Scan the result into the post struct
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.CreatedAt, &categories)
		if err != nil {
			return nil, err
		}

		// If categories are found, split them into a slice
		if categories.Valid {
			post.Categories = strings.Split(categories.String, ",")
		} else {
			post.Categories = []string{}
		}

		// Append the post to the list
		posts = append(posts, post)
	}

	// Check if there was an error during iteration
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Return the list of posts
	return posts, nil
}
