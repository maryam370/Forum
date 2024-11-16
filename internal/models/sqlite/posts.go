package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"session-db/internal/models"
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
	IsLiked    bool
}

type PostModel struct {
	DB *sql.DB
}

// Adjusted Insert method in PostModel
/*the Insert method now accepts userID as a parameter
and store it in the user_id column of the posts table.*/
func (m *PostModel) Insert(title, content string, userID int, categories []string, isLiked bool) error {
	// Insert the post into the posts table
	stmt := `INSERT INTO posts (title, content, user_id, createdAt) VALUES (?, ?, ?, datetime('now'))`
	result, err := m.DB.Exec(stmt, title, content, userID)
	if err != nil {
		return fmt.Errorf("failed to insert post: %w", err)
	}

	// Get the last inserted post ID
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	// Insert each category for the post into the cat_post table
	catStmt := `INSERT INTO cat_post (postid, catkey) VALUES (?, ?)`
	for i := 0; i < len(categories); i++ {
		_, err := m.DB.Exec(catStmt, id, categories[i])
		if err != nil {
			return err
		}
	}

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
func (m *PostModel) Fetch_Post_category(category string, myposts string, userID int, liked string) ([]Post, error) {
	var stmt string
	var args []interface{}

	// Base query that selects posts with their categories
	baseQuery := `
		SELECT p.id, p.title, p.content, p.createdAt, GROUP_CONCAT(c.catkey) AS categories
		FROM posts AS p
		LEFT JOIN cat_post AS c ON p.id = c.postid
		LEFT JOIN Likes AS l ON p.id = l.post_id
		GROUP BY p.id
	`
	// Handling query for "myposts" and category conditions
	if liked == "liked" {
		if category == "All" {
			// User wants to see all posts they created, regardless of category
			stmt = baseQuery + `HAVING l.user_id = ? AND is_like = 1 ORDER BY p.id DESC `
			args = append(args, userID)
		} else {
			// User wants to see their posts filtered by a specific category
			stmt = baseQuery + ` HAVING GROUP_CONCAT(c.catkey) LIKE ? AND  l.user_id = ? ORDER BY p.id DESC `
			args = append(args, "%"+category+"%", userID)
		}
	} else if myposts == "myposts" {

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
			stmt = baseQuery + `ORDER BY p.id DESC`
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

func (m *PostModel) LikeCounter(postID string) (int, error) {
	var likes []models.Like
	rows, err := m.DB.Query("SELECT is_like  FROM Likes WHERE post_id = ? AND is_like = 1 ", postID)
	if err != nil {
		return 0, errors.New(" not found")
	}
	defer rows.Close()

	for rows.Next() {
		var like models.Like
		if err := rows.Scan(&like.IsLike); err != nil {
			return 0, err
		}
		likes = append(likes, like)
	}
	return len(likes), nil
}
func (m *PostModel) DisLikeCounter(postID string) (int, error) {
	var likes []models.Like
	rows, err := m.DB.Query("SELECT is_like  FROM Likes WHERE post_id = ? AND is_like = -1 ", postID)
	if err != nil {
		return 0, errors.New(" not found")
	}
	defer rows.Close()

	for rows.Next() {
		var like models.Like
		if err := rows.Scan(&like.IsLike); err != nil {
			return 0, err
		}
		likes = append(likes, like)
	}
	return len(likes), nil
}
func (m *PostModel) AddLike(postID, userID, Liked string) {
	stat, err := m.DB.Prepare("INSERT INTO Likes (post_id, user_id, is_like) VALUES (?,?,?)")
	if err != nil {
		log.Println("Error preparing SQL statement:", err)
		return
	}
	user, err := m.GetUserByID(userID)
	if err != nil {
		log.Println("Error getting user:", err)
		return
	}
	_, err = stat.Exec(postID, user.ID, Liked)
	if err != nil {
		log.Println("Error executing SQL statement:", err)
		return
	}
}

func (m *PostModel) RemoveLike(postID, userID string) {
	stat, err := m.DB.Prepare("DELETE FROM Likes WHERE post_id = ? AND user_id = ?")
	if err != nil {
		log.Println("Error preparing SQL statement:", err)
		return
	}
	user, err := m.GetUserByID(userID)
	if err != nil {
		log.Println("Error getting user:", err)
		return
	}
	_, err = stat.Exec(postID, user.ID)
	if err != nil {
		log.Println("Error executing SQL statement:", err)
		return
	}
}

func (m *PostModel) UpdateLike(postID, userID, Liked string) {
	statement, err := m.DB.Prepare("UPDATE Likes SET is_like = ? WHERE post_id = ? AND user_id = ?")
	if err != nil {
		log.Println("Error preparing SQL statement:", err)
		return
	}
	user, err := m.GetUserByID(userID)
	if err != nil {
		log.Println("Error getting user:", err)
		return
	}
	_, err = statement.Exec(Liked, postID, user.ID)
	if err != nil {
		log.Println("Error executing SQL statement:", err)
		return
	}
}
func (m *PostModel) IsLike(postID, userID string) bool {
	user, err := m.GetUserByID(userID)
	if err != nil {
		log.Println("Error getting user:", err)
		return false
	}

	rows, err := m.DB.Query("SELECT is_like FROM Likes WHERE user_id = ? AND post_id = ? AND is_like = 1", user.ID, postID)
	if err != nil {
		log.Println("Error executing query:", err)
		return false
	}
	defer rows.Close()

	like := 0
	for rows.Next() {
		err := rows.Scan(&like)
		if err != nil {
			log.Println("Error scanning rows:", err)
			return false
		}
	}

	if err := rows.Err(); err != nil {
		log.Println("Error with rows:", err)
		return false
	}

	return like != 0
}

func (m *PostModel) IsDisLike(postID, userID string) bool {
	user, err := m.GetUserByID(userID)
	if err != nil {
		log.Println("Error getting user:", err)
		return false
	}

	rows, err := m.DB.Query("SELECT is_like FROM Likes WHERE user_id = ? AND post_id = ? AND is_like = -1", user.ID, postID)
	if err != nil {
		log.Println("Error executing query:", err)
		return false
	}
	defer rows.Close()

	like := 0
	for rows.Next() {
		err := rows.Scan(&like)
		if err != nil {
			log.Println("Error scanning rows:", err)
			return false
		}
	}

	if err := rows.Err(); err != nil {
		log.Println("Error with rows:", err)
		return false
	}

	return like != 0
}
func (m *PostModel) GetUserByID(username string) (*models.User, error) {
	var user models.User
	err := m.DB.QueryRow("SELECT id, name, email, password FROM users WHERE id = ?", username).
		Scan(&user.ID, &user.Email, &user.Name, &user.Password)
	if err != nil {
		log.Println("Error getting user by username:", err)
		return nil, errors.New("user not found")
	}
	return &user, nil
}

func (m *PostModel) GetPostByID(postID string) (*Post, error) {
	var post Post
	var createdAt time.Time
	err := m.DB.QueryRow("SELECT id, title, content, user_id, createdAt FROM posts WHERE id = ?", postID).
		Scan(&post.ID, &post.Title, &post.Content, &post.userID, &createdAt)
	if err != nil {
		log.Println("Error getting post by ID:", err)
		return nil, errors.New("post not found")
	}
	//post.CreatedAt = createdAt.Format("2006-01-02 15:04:05")
	return &post, nil
}

func (m *PostModel) CreateComment(userID, postID, comment string) error {
	user, err := m.GetUserByID(userID)
	if err != nil {
		return fmt.Errorf("failed to fetch user: %w", err)
	}
	stmt, err := m.DB.Prepare("INSERT INTO comments (post_id , user_id, Author , comment) VALUES(?,?,?,?)")
	if err != nil {
		return fmt.Errorf("failed to prepare SQL statement: %w", err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(postID, user.ID, user.Email, comment)
	if err != nil {
		return fmt.Errorf("failed to execute SQL statement: %w", err)
	}
	return nil
}

func (m *PostModel) GetCommentsByPostID(postID string) ([]models.Comment, error) {
	var comments []models.Comment
	rows, err := m.DB.Query("SELECT id, user_id, Author ,comment , created_at FROM comments WHERE post_id = ?", postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var comment models.Comment
		var createdAt time.Time
		if err := rows.Scan(&comment.ID, &comment.User_ID, &comment.Author, &comment.Content, &createdAt); err != nil {
			return nil, err
		}
		comment.Created_at = createdAt.Format("2006-01-02 15:04:05")
		comments = append(comments, comment)
	}
	return comments, nil
}

func (m *PostModel) CommentLikeCounter(CommentID string) (int, error) {
	var likes []models.CommentLike
	rows, err := m.DB.Query("SELECT is_like  FROM commentlikes WHERE comment_id = ? AND is_like = 1 ", CommentID)
	if err != nil {
		return 0, errors.New(" not found")
	}
	defer rows.Close()

	for rows.Next() {
		var like models.CommentLike
		if err := rows.Scan(&like.IsLike); err != nil {
			return 0, err
		}
		likes = append(likes, like)
	}
	return len(likes), nil
}

func (m *PostModel) CommentDisLikeCounter(CommentID string) (int, error) {
	var likes []models.CommentLike
	rows, err := m.DB.Query("SELECT is_like  FROM commentlikes WHERE comment_id = ? AND is_like = -1 ", CommentID)
	if err != nil {
		return 0, errors.New(" not found")
	}
	defer rows.Close()

	for rows.Next() {
		var like models.CommentLike
		if err := rows.Scan(&like.IsLike); err != nil {
			return 0, err
		}
		likes = append(likes, like)
	}
	return len(likes), nil
}

func (m *PostModel) CommentAddLike(CommentID, userID, Liked string) {
	stat, err := m.DB.Prepare("INSERT INTO commentlikes (comment_id , user_id, is_like) VALUES (?,?,?)")
	if err != nil {
		log.Println("Error preparing SQL statement:", err)
		return
	}
	user, err := m.GetUserByID(userID)
	if err != nil {
		log.Println("Error getting user:", err)
		return
	}
	_, err = stat.Exec(CommentID, user.ID, Liked)
	if err != nil {
		log.Println("Error executing SQL statement:", err)
		return
	}
}

func (m *PostModel) CommentRemoveLike(CommentID, userID string) {
	stat, err := m.DB.Prepare("DELETE FROM commentlikes WHERE comment_id = ? AND user_id = ?")
	if err != nil {
		log.Println("Error preparing SQL statement:", err)
		return
	}
	user, err := m.GetUserByID(userID)
	if err != nil {
		log.Println("Error getting user:", err)
		return
	}
	_, err = stat.Exec(CommentID, user.ID)
	if err != nil {
		log.Println("Error executing SQL statement:", err)
		return
	}
}

func (m *PostModel) CommentUpdateLike(CommentID, userID, Liked string) {
	statement, err := m.DB.Prepare("UPDATE commentlikes SET is_like = ? WHERE comment_id = ? AND user_id = ?")
	if err != nil {
		log.Println("Error preparing SQL statement:", err)
		return
	}
	user, err := m.GetUserByID(userID)
	if err != nil {
		log.Println("Error getting user:", err)
		return
	}
	_, err = statement.Exec(Liked, CommentID, user.ID)
	if err != nil {
		log.Println("Error executing SQL statement:", err)
		return
	}
}

func (m *PostModel) CommentIsLike(CommentID, userID string) bool {
	user, err := m.GetUserByID(userID)
	if err != nil {
		log.Println("Error getting user:", err)
		return false
	}

	rows, err := m.DB.Query("SELECT is_like FROM commentlikes WHERE user_id = ? AND comment_id = ? AND is_like = 1", user.ID, CommentID)
	if err != nil {
		log.Println("Error executing query:", err)
		return false
	}
	defer rows.Close()
	like := 0
	for rows.Next() {
		err := rows.Scan(&like)
		if err != nil {
			log.Println("Error scanning rows:", err)
			return false
		}
	}
	if err := rows.Err(); err != nil {
		log.Println("Error with rows:", err)
		return false
	}
	return like != 0
}

func (m *PostModel) CommentIsDisLike(CommentID, userID string) bool {
	user, err := m.GetUserByID(userID)
	if err != nil {
		log.Println("Error getting user:", err)
		return false
	}

	rows, err := m.DB.Query("SELECT is_like FROM commentlikes WHERE user_id = ? AND comment_id = ? AND is_like = -1", user.ID, CommentID)
	if err != nil {
		log.Println("Error executing query:", err)
		return false
	}
	defer rows.Close()
	like := 0
	for rows.Next() {
		err := rows.Scan(&like)
		if err != nil {
			log.Println("Error scanning rows:", err)
			return false
		}
	}

	if err := rows.Err(); err != nil {
		log.Println("Error with rows:", err)
		return false
	}

	return like != 0
}
