package models

// PostShow represents a post with metadata for display
type PostShow struct {
	ID         int
	Title      string
	Content    string
	CreatedAt  string
	Categories []string
	Likes      int
	Dislikes   int
}
