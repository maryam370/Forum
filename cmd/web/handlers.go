package main

import (
	"errors"
	"net/http"
	"regexp"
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
	/*retrieve the userID from the session in the StorePost function
	  and pass it to the Insert method. */
	userID, ok := session.Values["userId"].(int)
	if !ok || userID == 0 {
		http.Error(w, "User not logged in", http.StatusUnauthorized)
		return
	}

	categories := r.Form["category"] // Get all selected categories
	err = app.posts.Insert(r.PostForm.Get("title"), r.PostForm.Get("content"), userID, categories)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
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
		if err != nil {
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
