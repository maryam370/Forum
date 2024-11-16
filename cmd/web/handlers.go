package main

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
)

func (app *app) storeLogin(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Unable to process form", http.StatusBadRequest)
		return
	}

	email := r.PostForm.Get("email")
	password := r.PostForm.Get("password")

	// Authenticate user
	id, errMsg, err := app.users.Authenticate(email, password)
	if err != nil {
		http.Error(w, "Server error, please try again", http.StatusInternalServerError)
		return
	}

	if errMsg != "" {
		// Render login page with the error message and user inputs
		app.render(w, r, "login.page.html", pageData{
			"ErrorMessage": errMsg,
			"Email":        email,
			"Password":     password,
		})
		return
	}

	// Proceed with session handling if authenticated successfully
	session, _ := app.session.Get(r, "session-DB")
	session.Values["userId"] = id
	session.Values[42] = 43
	err = session.Save(r, w)
	if err != nil {
		http.Error(w, "Unable to save session", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusFound)
}

func (app *app) getLogin(w http.ResponseWriter, r *http.Request) {
	// t, err := template.ParseFiles("./assets/html/login.page.html")
	// if err != nil {
	// 	http.Error(w, err.Error(), 500)
	// 	return
	// }
	// t.Execute(w, nil)
	app.render(w, r, "login.page.html", nil)
}

func (app *app) storeRegister(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Unable to process form", http.StatusBadRequest)
		return
	}

	name := r.PostForm.Get("name")
	email := r.PostForm.Get("email")
	password := r.PostForm.Get("password")

	// Validate username
	if err := validateUsername(name); err != nil {
		app.render(w, r, "register.page.html", pageData{
			"ErrorMessage": err.Error(),
			"Name":         name,  // Retain user input
			"Email":        email, // Retain user input
			"Password":     password,
		})
		return
	}

	// Validate email
	if err := validateEmail(email); err != nil {
		app.render(w, r, "register.page.html", pageData{
			"ErrorMessage": err.Error(),
			"Name":         name,  // Retain user input
			"Email":        email, // Retain user input
			"Password":     password,
		})
		return
	}

	// Validate password
	if err := validatePassword(password); err != nil {
		app.render(w, r, "register.page.html", pageData{
			"ErrorMessage": err.Error(),
			"Name":         name,  // Retain user input
			"Email":        email, // Retain user input
			"Password":     password,
		})
		return
	}

	err = app.users.Insert(name, email, password)
	if err != nil {
		app.render(w, r, "register.page.html", pageData{
			"ErrorMessage": "Error inserting user",
			"Name":         name,  // Retain user input
			"Email":        email, // Retain user input
		})
		return
	}

	http.Redirect(w, r, "/login", http.StatusFound)
}

// Function to validate username
func validateUsername(username string) error {
	usernameRegex := `^[a-zA-Z0-9_]{3,20}$`
	matched, _ := regexp.MatchString(usernameRegex, username)
	if !matched {
		return errors.New("Username must be 3-20 characters long and can only contain letters, numbers, and underscores")
	}
	return nil
}

// Function to validate email
func validateEmail(email string) error {
	// Example regex for email validation
	emailRegex := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(emailRegex, email)
	if !matched {
		return errors.New("Invalid email format")
	}
	return nil
}

// Function to validate password
func validatePassword(password string) error {
	// Check password length
	if len(password) < 8 || len(password) > 24 {
		return errors.New("Password must be between 8 and 24 characters long")
	}

	// Check for at least one uppercase letter
	if matched, _ := regexp.MatchString(`[A-Z]`, password); !matched {
		return errors.New("Password must contain at least one uppercase letter")
	}

	// Check for at least one lowercase letter
	if matched, _ := regexp.MatchString(`[a-z]`, password); !matched {
		return errors.New("Password must contain at least one lowercase letter")
	}

	// Check for at least one digit
	if matched, _ := regexp.MatchString(`\d`, password); !matched {
		return errors.New("Password must contain at least one number")
	}

	// Check for at least one special character
	if matched, _ := regexp.MatchString(`[@$!%*?&#]`, password); !matched {
		return errors.New("Password must contain at least one special character")
	}

	return nil
}

func (app *app) getRegister(w http.ResponseWriter, r *http.Request) {
	// t, err := template.ParseFiles("./assets/html/register.page.html")
	// if err != nil {
	// 	http.Error(w, err.Error(), 500)
	// 	return
	// }
	// t.Execute(w, nil)
	app.render(w, r, "register.page.html", nil)
}
func (app *app) CreatePost(w http.ResponseWriter, r *http.Request) {
	// t, err := template.ParseFiles("./assets/html/create.posts.page.html")
	// if err != nil {
	// 	http.Error(w, err.Error(), 500)
	// 	return
	// }
	// t.Execute(w, nil)
	app.render(w, r, "post.create.page.html", nil)
}

func (app *app) StorePost(w http.ResponseWriter, r *http.Request) {
	// Parse the form data
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	// Retrieve the logged-in user ID from the session
	session, err := app.session.Get(r, "session-DB")
	if err != nil {
		http.Error(w, "Unable to retrieve session", http.StatusInternalServerError)
		return
	}

	// Retrieve the userID from the session
	userID, ok := session.Values["userId"].(int)
	if !ok || userID == 0 {
		http.Error(w, "User not logged in", http.StatusUnauthorized)
		return
	}

	// Retrieve the form values
	title := r.PostForm.Get("title")
	content := r.PostForm.Get("content")
	categories := r.Form["category"] // Get all selected categories as a slice of strings

	// Set default value for isLiked (this example assumes a checkbox for liking)
	isLiked := false
	if r.PostForm.Get("isLiked") == "on" {
		isLiked = true
	}

	// Check if title and content are not empty
	if title == "" || content == "" {
		http.Error(w, "Title and content cannot be empty", http.StatusBadRequest)
		return
	}

	// Call the Insert method from PostModel, passing userID, categories, and isLiked
	err = app.posts.Insert(title, content, userID, categories, isLiked)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	// Redirect to the home page after successful insertion
	http.Redirect(w, r, "/", http.StatusFound)
}


func (app *app) getHome(w http.ResponseWriter, r *http.Request) {

	// posts, err := app.posts.All()

	// if err != nil {
	// 	http.Error(w, err.Error(), 500)
	// 	return
	// }

	// t, err := template.ParseFiles("./assets/html/home.page.html")
	// if err != nil {
	// 	http.Error(w, err.Error(), 500)
	// 	return
	// }
	// //fmt.Println(posts)
	// t.Execute(w, map[string]any{"posts": posts})
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	category_selected := r.PostFormValue("select_bar")

	myposts := r.PostFormValue("myposts")

	// Retrieve the logged-in user ID from the session
	session, err := app.session.Get(r, "session-DB")
	if err != nil {
		http.Error(w, "Unable to retrieve session", http.StatusInternalServerError)
		return
	}
	/*retrieve the userID from the session in the StorePost function
	  and pass it to the Insert method. */
	userID, ok := session.Values["userId"].(int)
	if !ok {
		if err!= nil {
			http.Error(w, "Unable to retrieve session", http.StatusInternalServerError)
			return
		}

	}
	if myposts == "on" && userID == 0 {
		// Redirect the user to the login page
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	Posts, err := app.posts.Fetch_Post_category(category_selected, myposts, userID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	app.render(w, r, "home.page.html", pageData{"Posts": Posts})
	return

}

func (app *app) Logout(w http.ResponseWriter, r *http.Request) {
	// Get the session
	session, err := app.session.Get(r, "session-DB")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Clear the session values
	session.Values["userId"] = nil
	session.Values[42] = nil // Clear any other session values you may have set

	// Save the session changes
	err = session.Save(r, w)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Redirect to the login page or home page
	http.Redirect(w, r, "/", http.StatusFound)
}

func (app *app) ViewPostHandler(w http.ResponseWriter, r *http.Request) {

    // Retrieve the logged-in user ID from the session
    session, err := app.session.Get(r, "session-DB")
    if err != nil {
        http.Error(w, "Unable to retrieve session", http.StatusInternalServerError)
        return
    }

    // Check if user ID exists in the session
    userID, ok := session.Values["userId"].(int)
    isLoggedIn := ok && userID != 0

    // Extract the post ID from the query parameters
    postID := r.URL.Query().Get("id")
    
    // Fetch the post by ID from the database
    post, err := app.posts.GetPostByID(postID)
    if err != nil {
        // If post not found, return 404
        http.NotFound(w, r)
        return
    }

	comments, err := app.posts.GetCommentsByPostID(postID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError) // 500
		return
	}

	var CommentDetails []map[string]interface{}
	for _, comment := range comments {
		
		CommentlikeCount , _ := app.posts.CommentLikeCounter(strconv.Itoa(comment.ID))
		CommentDislikeCount , _ := app.posts.CommentDisLikeCounter(strconv.Itoa(comment.ID))
		
		commentDetail := map[string]interface{}{
			"PostID" :		postID,
			"id":			 comment.ID,
			"Author":        comment.Author,
			"comment":       comment.Content,
			"created_at":    comment.Created_at,
			"CommentUserID": comment.User_ID,
			"IsLoggedIn": 	isLoggedIn,
			"likes" : 		CommentlikeCount,
			"DisLikes" : 	CommentDislikeCount,

		}
		CommentDetails = append(CommentDetails, commentDetail)
	}


    // Fetch like and dislike counts
    likeCount, err := app.posts.LikeCounter(postID)
    if err != nil {
        http.Error(w, "Error fetching like count", http.StatusInternalServerError)
        return
    }

    dislikeCount, err := app.posts.DisLikeCounter(postID)
    if err != nil {
        http.Error(w, "Error fetching dislike count", http.StatusInternalServerError)
        return
    }

    // Prepare data to render on the page
    pageData := map[string]interface{}{
        "id":      postID,
        "Title":       post.Title,
        "Content":     post.Content,
        "IsLoggedIn":  isLoggedIn,
        "Likes":   likeCount,
        "DisLikes": dislikeCount,
		"Comments":   CommentDetails,
    }

    // Render the page with the post data
    app.render(w, r, "view.post.html", pageData)
}

func (app *app) LikeHandler(w http.ResponseWriter, r *http.Request) {
    // Retrieve the logged-in user ID from the session
    session, err := app.session.Get(r, "session-DB")
    if err != nil {
        http.Error(w, "Unable to retrieve session", http.StatusInternalServerError)
        return
    }

    user, ok := session.Values["userId"].(int)
    if !ok || user == 0 {
        http.Error(w, "User not logged in", http.StatusUnauthorized)
        return
    }
	userID := strconv.Itoa(user)
    // Get postID and like/dislike values from the query parameters
    postID := r.URL.Query().Get("post_id")	
    like := r.URL.Query().Get("like") // "1" for like, "-1" for dislike
    // Validate the parameters
    if postID == "" || (like != "1" && like != "-1") {
        http.Error(w, "Bad request: Missing PostID or invalid Like value", http.StatusBadRequest)
        return
    }

    // Update like or dislike in the database
    if like == "1" {
        // If user has already liked, remove like, otherwise add like
        if app.posts.IsLike(postID, userID) {
            app.posts.RemoveLike(postID, userID)
        } else if app.posts.IsDisLike(postID, userID) {
            app.posts.UpdateLike(postID, userID, "1") // Change dislike to like
        } else {
            app.posts.AddLike(postID, userID, "1")
        }
    } else if like == "-1" {
        // If user has already disliked, remove dislike, otherwise add dislike
        if app.posts.IsDisLike(postID, userID) {
            app.posts.RemoveLike(postID, userID)
        } else if app.posts.IsLike(postID, userID) {
            app.posts.UpdateLike(postID, userID, "-1") // Change like to dislike
        } else {
            app.posts.AddLike(postID, userID, "-1")
        }
    }

    // After processing, redirect to the post page
    http.Redirect(w, r, "/post/view?id="+postID, http.StatusSeeOther)
}


func (app *app) LikeCommentHandler(w http.ResponseWriter, r *http.Request) {
	// Retrieve the logged-in user ID from the session
    session, err := app.session.Get(r, "session-DB")
    if err != nil {
        http.Error(w, "Unable to retrieve session", http.StatusInternalServerError)
        return
    }

    user, ok := session.Values["userId"].(int)
    if !ok || user == 0 {
        http.Error(w, "User not logged in", http.StatusUnauthorized)
        return
    }
	userID := strconv.Itoa(user)

	commentID := r.URL.Query().Get("Comment_id")
	like := r.URL.Query().Get("like") // "1" for like, "0" for dislike
	postID := r.URL.Query().Get("post_id")

	// Logic to update the like/dislike in the database
	if commentID == "" || (like != "1" && like != "-1") {
		http.Error(w, "Bad request: Missing PostID or Comment", http.StatusBadRequest) // 400 Bad Request
		return
	}

	if like == "1" {
		if app.posts.CommentIsLike(commentID, userID) {
			app.posts.CommentRemoveLike(commentID, userID)
			
		} else if app.posts.CommentIsDisLike(commentID, userID) {
			app.posts.CommentUpdateLike(commentID, userID, "1")

		} else {
			app.posts.CommentAddLike(commentID, userID, "1")
		}
	} else if like == "-1" {
		if app.posts.CommentIsDisLike(commentID, userID) {
			app.posts.CommentRemoveLike(commentID, userID)

		} else if app.posts.CommentIsLike(commentID, userID) {
			app.posts.CommentUpdateLike(commentID, userID, "-1")

		} else {
			app.posts.CommentAddLike(commentID, userID, "-1")
		}
	}

	http.Redirect(w, r, "/post/view?id="+postID, http.StatusSeeOther)


}

func(app *app) CommentHandler(w http.ResponseWriter, r *http.Request) {
// Retrieve the logged-in user ID from the session
session, err := app.session.Get(r, "session-DB")
if err != nil {
	http.Error(w, "Unable to retrieve session", http.StatusInternalServerError)
	return
}

user, ok := session.Values["userId"].(int)
if !ok || user == 0 {
	http.Error(w, "User not logged in", http.StatusUnauthorized)
	return
}
userID := strconv.Itoa(user)
	// Extract form values
	postId := r.FormValue("PostID")
	comment := r.FormValue("PostComment")

	// Check if required fields are present
	if postId == "" || comment == "" {
		http.Error(w, "Bad request: Missing PostID or Comment", http.StatusBadRequest) // 400
		return
	}

	// Attempt to create comment
	err = app.posts.CreateComment(userID, postId, comment)
	if err != nil {
		http.Error(w, "Internal server error 500", http.StatusInternalServerError) // 500
		return
	}

	// Redirect to the post page after successful comment creation
	http.Redirect(w, r, "/post/view?id="+postId, http.StatusFound)
}