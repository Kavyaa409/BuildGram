package main
import "time"
type User struct{
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	// Using a pointer *string so that if Bio is empty/null, 
	// it maps cleanly to null in JSON instead of an empty string "".
	Bio      *string `json:"bio"`
}
type Post struct {
	ID         int       `json:"id"`
	UserID     int       `json:"user_id"`
	ImageURL   string    `json:"image_url"`
	// Captions are optional on Instagram, so we make it a pointer to support null/omitted.
	Caption    *string   `json:"caption"`
	Timestamp  time.Time `json:"timestamp"`
	LikesCount int       `json:"likes_count"`
}
type Comment struct {
	ID        int       `json:"id"`
	PostID    int       `json:"post_id"`
	UserID    int       `json:"user_id"`
	Text      string    `json:"text"`
	Timestamp time.Time `json:"timestamp"`
}
