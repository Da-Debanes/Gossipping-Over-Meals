package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/database"
	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/handlers"
)

// SetupRoutes lists the routes the router will be listening to
func SetupRoutes(router *gin.Engine, s *database.Store, jwtSecret string) {
	router.GET("/topics", handlers.GetTopics(s))
	router.GET("/topics/:id", handlers.GetTopicByID(s))

	router.GET("/topics/:id/posts", handlers.GetTopicPosts(s))
	router.GET("/posts/:id", handlers.GetPostByID(s))

	router.GET("/posts/:id/comments", handlers.GetPostComments(s))

	router.POST("/auth/register", handlers.PostNewUser(s))
	router.POST("/auth/login", handlers.PostLogIn(s, jwtSecret))

	loggedIn := router.Group("/")
	loggedIn.Use(handlers.RequireLogin(jwtSecret))
	{
		loggedIn.POST("/topics", handlers.PostNewTopic(s))
		loggedIn.PATCH("/topics/:id", handlers.PatchTopicByID(s))
		loggedIn.DELETE("/topics/:id", handlers.DeleteTopicByID(s))

		loggedIn.POST("/posts", handlers.PostNewPost(s))
		loggedIn.DELETE("/posts/:id", handlers.DeletePostByID(s))
		loggedIn.PUT("/posts/:id", handlers.PutPostByID(s))

		loggedIn.POST("/comments", handlers.PostNewComment(s))
		loggedIn.PATCH("/comments/:id", handlers.PatchCommentByID(s))
		loggedIn.DELETE("/comments/:id", handlers.DeleteCommentByID(s))
	}
}
