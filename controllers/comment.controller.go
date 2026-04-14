package controllers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/wpcodevo/golang-mongodb/models"
	"github.com/wpcodevo/golang-mongodb/services"
)

type CommentController struct {
	commentService services.CommentService
	postService    services.PostService
}

func NewCommentController(commentService services.CommentService, postService services.PostService) CommentController {
	return CommentController{commentService, postService}
}

func (cc *CommentController) CreateComment(ctx *gin.Context) {
	currentUser := ctx.MustGet("currentUser").(*models.DBResponse)
	postId := ctx.Param("postId")

	var comment *models.CreateCommentRequest
	if err := ctx.ShouldBindJSON(&comment); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": err.Error()})
		return
	}

	comment.PostId = postId
	comment.User = currentUser.ID.Hex()

	newComment, err := cc.commentService.CreateComment(comment)
	if err != nil {
		if strings.Contains(err.Error(), "post not found") {
			ctx.JSON(http.StatusNotFound, gin.H{"status": "fail", "message": "Post not found"})
			return
		}
		if strings.Contains(err.Error(), "cannot be empty") || strings.Contains(err.Error(), "cannot exceed") {
			ctx.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadGateway, gin.H{"status": "fail", "message": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"status": "success", "data": newComment})
}

func (cc *CommentController) UpdateComment(ctx *gin.Context) {
	currentUser := ctx.MustGet("currentUser").(*models.DBResponse)
	commentId := ctx.Param("commentId")

	comment, err := cc.commentService.FindCommentById(commentId)
	if err != nil {
		if strings.Contains(err.Error(), "Id exists") {
			ctx.JSON(http.StatusNotFound, gin.H{"status": "fail", "message": "Comment not found"})
			return
		}
		ctx.JSON(http.StatusBadGateway, gin.H{"status": "fail", "message": err.Error()})
		return
	}

	if comment.User != currentUser.ID.Hex() {
		ctx.JSON(http.StatusForbidden, gin.H{"status": "fail", "message": "You are not authorized to update this comment"})
		return
	}

	var updateData *models.UpdateCommentRequest
	if err := ctx.ShouldBindJSON(&updateData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": err.Error()})
		return
	}

	updatedComment, err := cc.commentService.UpdateComment(commentId, updateData)
	if err != nil {
		if strings.Contains(err.Error(), "cannot be empty") || strings.Contains(err.Error(), "cannot exceed") {
			ctx.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadGateway, gin.H{"status": "fail", "message": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"status": "success", "data": updatedComment})
}

func (cc *CommentController) GetCommentsByPostId(ctx *gin.Context) {
	postId := ctx.Param("postId")
	var page = ctx.DefaultQuery("page", "1")
	var limit = ctx.DefaultQuery("limit", "10")

	intPage, err := strconv.Atoi(page)
	if err != nil {
		ctx.JSON(http.StatusBadGateway, gin.H{"status": "fail", "message": err.Error()})
		return
	}

	intLimit, err := strconv.Atoi(limit)
	if err != nil {
		ctx.JSON(http.StatusBadGateway, gin.H{"status": "fail", "message": err.Error()})
		return
	}

	comments, total, err := cc.commentService.FindCommentsByPostId(postId, intPage, intLimit)
	if err != nil {
		ctx.JSON(http.StatusBadGateway, gin.H{"status": "fail", "message": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"status": "success", "total": total, "results": len(comments), "data": comments})
}

func (cc *CommentController) DeleteComment(ctx *gin.Context) {
	currentUser := ctx.MustGet("currentUser").(*models.DBResponse)
	commentId := ctx.Param("commentId")

	comment, err := cc.commentService.FindCommentById(commentId)
	if err != nil {
		if strings.Contains(err.Error(), "Id exists") {
			ctx.JSON(http.StatusNotFound, gin.H{"status": "fail", "message": "Comment not found"})
			return
		}
		ctx.JSON(http.StatusBadGateway, gin.H{"status": "fail", "message": err.Error()})
		return
	}

	post, err := cc.postService.FindPostById(comment.PostId)
	if err != nil {
		ctx.JSON(http.StatusBadGateway, gin.H{"status": "fail", "message": err.Error()})
		return
	}

	if comment.User != currentUser.ID.Hex() && post.User != currentUser.ID.Hex() {
		ctx.JSON(http.StatusForbidden, gin.H{"status": "fail", "message": "You are not authorized to delete this comment"})
		return
	}

	err = cc.commentService.DeleteComment(commentId)
	if err != nil {
		if strings.Contains(err.Error(), "Id exists") {
			ctx.JSON(http.StatusNotFound, gin.H{"status": "fail", "message": "Comment not found"})
			return
		}
		ctx.JSON(http.StatusBadGateway, gin.H{"status": "fail", "message": err.Error()})
		return
	}

	ctx.JSON(http.StatusNoContent, nil)
}
