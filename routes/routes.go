package routes

import (
	"github.com/gin-gonic/gin"
	"gin/handlers"
)

func RegisterRoutes(r *gin.Engine) {
	posts := r.Group("/posts")
	{
		posts.POST("", handlers.CreatePost)
		posts.GET("", handlers.GetPosts)
		posts.GET("/:id", handlers.GetPost)
		posts.PUT("/:id", handlers.UpdatePost)
		posts.DELETE("/:id", handlers.DeletePost)
	}
}
