package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/wpcodevo/golang-mongodb/controllers"
	"github.com/wpcodevo/golang-mongodb/middleware"
	"github.com/wpcodevo/golang-mongodb/services"
)

type CommentRouteController struct {
	commentController controllers.CommentController
}

func NewCommentControllerRoute(commentController controllers.CommentController) CommentRouteController {
	return CommentRouteController{commentController}
}

func (r *CommentRouteController) CommentRoute(rg *gin.RouterGroup, userService services.UserService) {
	router := rg.Group("/posts/:postId/comments")
	router.Use(middleware.DeserializeUser(userService))

	router.POST("/", r.commentController.CreateComment)
	router.GET("/", r.commentController.GetCommentsByPostId)

	commentRouter := rg.Group("/comments")
	commentRouter.Use(middleware.DeserializeUser(userService))

	commentRouter.PATCH("/:commentId", r.commentController.UpdateComment)
	commentRouter.DELETE("/:commentId", r.commentController.DeleteComment)
}
