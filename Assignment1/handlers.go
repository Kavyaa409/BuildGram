package main

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Bio      string `json:"bio"`
}

type CreatePostRequest struct {
	UserID   int    `json:"userID" binding:"required"`
	ImageURL string `json:"imageURL" binding:"required"`
	Caption  string `json:"caption" binding:"required"`
}

type CreateCommentRequest struct {
	UserID int    `json:"userID" binding:"required"`
	Text   string `json:"text" binding:"required"`
}

type PostWithComments struct {
	Post     Post      `json:"post"`
	Comments []Comment `json:"comments"`
}

func createUser(c *gin.Context) {
	var req CreateUserRequest

	// Validates fields mapping directly to standard HTTP Bad Request
	if err := c.ShouldBindJSON(&req); err != nil {
		errorResponse(c, http.StatusBadRequest, "missing required fields")
		return
	}

	// Handling our nullable optional Bio pointer structure
	var bioPtr *string
	if req.Bio != "" {
		// Take the memory reference of req.Bio
		bio := req.Bio
		bioPtr = &bio
	}

	user := User{
		ID:       nextUserID,
		Username: req.Username,
		Email:    req.Email,
		Bio:      bioPtr,
	}

	nextUserID++
	users = append(users, user)

	successResponse(c, http.StatusCreated, user)
}

func getUser(c *gin.Context) {
	idStr := c.Param("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "invalid user id")
		return
	}

	for _, user := range users {
		if user.ID == id {
			successResponse(c, http.StatusOK, user)
			return
		}
	}

	errorResponse(c, http.StatusNotFound, "user not found")
}

// createPost stores an image record created by an existing user.
func createPost(c *gin.Context) {
	var req CreatePostRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		errorResponse(c, http.StatusBadRequest, "missing required fields")
		return
	}

	// Validate whether the UserID sending the post actually exists.
	// This prevents orphan posts without a valid author!
	userExists := false
	for _, u := range users {
		if u.ID == req.UserID {
			userExists = true
			break
		}
	}

	if !userExists {
		errorResponse(c, http.StatusBadRequest, "invalid user id: user does not exist")
		return
	}

	// Set Caption pointer appropriately
	var captionPtr *string
	if req.Caption != "" {
		capVal := req.Caption
		captionPtr = &capVal
	}

	post := Post{
		ID:         nextPostID,
		UserID:     req.UserID,
		ImageURL:   req.ImageURL,
		Caption:    captionPtr,
		Timestamp:  time.Now(),
		LikesCount: 0,
	}

	nextPostID++
	posts = append(posts, post)

	successResponse(c, http.StatusCreated, post)
}

func getAllPosts(c *gin.Context) {
	successResponse(c, http.StatusOK, posts)
}

func getPost(c *gin.Context) {
	idStr := c.Param("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "invalid post id")
		return
	}

	var foundPost Post
	postFound := false

	for _, post := range posts {
		if post.ID == id {
			foundPost = post
			postFound = true
			break
		}
	}

	if !postFound {
		errorResponse(c, http.StatusNotFound, "post not found")
		return
	}

	var postComments []Comment

	for _, comment := range comments {
		if comment.PostID == id {
			postComments = append(postComments, comment)
		}
	}

	successResponse(c, http.StatusOK, PostWithComments{
		Post:     foundPost,
		Comments: postComments,
	})
}

func likePost(c *gin.Context) {
	idStr := c.Param("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "invalid post id")
		return
	}

	for i := range posts {
		if posts[i].ID == id {

			posts[i].LikesCount++

			successResponse(c, http.StatusOK, gin.H{
				"id":         posts[i].ID,
				"likesCount": posts[i].LikesCount,
			})

			return
		}
	}

	errorResponse(c, http.StatusNotFound, "post not found")
}

func createComment(c *gin.Context) {
	postIDStr := c.Param("id")

	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "invalid post id")
		return
	}

	var req CreateCommentRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		errorResponse(c, http.StatusBadRequest, "missing required fields")
		return
	}

	comment := Comment{
		ID:        nextCommentID,
		PostID:    postID,
		UserID:    req.UserID,
		Text:      req.Text,
		Timestamp: time.Now(),
	}

	nextCommentID++
	comments = append(comments, comment)

	successResponse(c, http.StatusCreated, comment)
}