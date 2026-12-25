package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/database"
	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/handlers"
)

// List of routes the router will be listening to
func SetupRoutes(router *gin.Engine, s *database.Store, jwtSecret string) {
	router.GET("/topics", handlers.GetTopics(s))
	router.GET("/topics/:id", handlers.GetTopicByID(s))
	router.POST("/topics", handlers.PostNewTopic(s))
	router.PATCH("/topics/:id", handlers.PatchTopicByID(s))
	router.DELETE("/topics/:id", handlers.DeleteTopicByID(s))

	router.GET("/topics/:id/posts", handlers.GetTopicPosts(s))
	router.GET("/posts/:id", handlers.GetPostByID(s))
	router.POST("/posts", handlers.PostNewPost(s))
	router.DELETE("/posts/:id", handlers.DeletePostByID(s))
	router.PUT("/posts/:id", handlers.PutPostByID(s))

	router.GET("/posts/:id/comments", handlers.GetPostComments(s))
	router.POST("/comments", handlers.PostNewComment(s))
	router.PATCH("/comments/:id", handlers.PatchCommentByID(s))
	router.DELETE("/comments/:id", handlers.DeleteCommentByID(s))

	router.POST("/auth/register", handlers.PostNewUser(s))
	router.POST("/auth/login", handlers.PostLogIn(s, jwtSecret))
}
