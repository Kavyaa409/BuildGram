package main

import "github.com/gin-gonic/gin"

func main() {
	r := gin.Default()
	r.Use(RequestLogger())

	api := r.Group("/api/v1")
	{
		api.POST("/users", createUser)
		api.GET("/users/:id", getUser)
		api.POST("/posts", createPost)
		api.GET("/posts", getAllPosts)
        api.GET("/posts/:id", getPost)
        api.POST("/posts/:id/like", likePost)
		api.POST("/posts/:id/comments", createComment)
	}

	r.Run(":8080")
}


