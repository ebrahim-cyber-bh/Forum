package main

import (
	db "forum/Backend/DB"
	"forum/Backend/home"
	"forum/Backend/login"
	"forum/Backend/posts"
	"forum/Backend/profile"
	register "forum/Backend/Register"
	"log"
	"net/http"
	"os"
)

func main() {
	// Set up the database: open the file, create the tables, seed the categories
	db.InitDB()
	db.InitCategories()

	mux := http.NewServeMux()

	// Static assets
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.Handle("/backgrounds/", http.StripPrefix("/backgrounds/", http.FileServer(http.Dir("backgrounds"))))

	// Pages
	mux.HandleFunc("/", home.WelcomePage)
	mux.HandleFunc("/homePage", home.AllPosts)
	mux.HandleFunc("/about", home.AboutPage)

	// Categories
	mux.HandleFunc("/category/general", home.GeneralPosts)
	mux.HandleFunc("/category/minecraft", home.MinecraftPosts)
	mux.HandleFunc("/category/souls", home.SoulsPosts)
	mux.HandleFunc("/category/online", home.OnlinePosts)
	mux.HandleFunc("/category/story", home.StoryPosts)

	// Auth
	mux.HandleFunc("/register", register.RegisterHandler)
	mux.HandleFunc("/login", login.LoginHandler)
	mux.HandleFunc("/logout", login.LogoutHandler)

	// Posts, comments and interactions
	mux.HandleFunc("/createpost", posts.PostHandler)
	mux.HandleFunc("/create-post", posts.PostHandler) // alias used by profile.html
	mux.HandleFunc("/post", posts.PostShowHandler)
	mux.HandleFunc("/post/comment", posts.CommentOnPostHandler)
	mux.HandleFunc("/post/like", posts.LikePostHandler)    // reads post_id
	mux.HandleFunc("/comment/like", posts.LikePostHandler) // reads comment_id

	// Profiles
	mux.HandleFunc("/profile", profile.ProfileHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}

	log.Printf("Forum running on http://localhost:%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal("Server failed to start: ", err)
	}
}
