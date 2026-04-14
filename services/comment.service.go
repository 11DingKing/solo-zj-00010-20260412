package services

import "github.com/wpcodevo/golang-mongodb/models"

type CommentService interface {
	CreateComment(*models.CreateCommentRequest) (*models.DBComment, error)
	UpdateComment(string, *models.UpdateCommentRequest) (*models.DBComment, error)
	FindCommentById(string) (*models.DBComment, error)
	FindCommentsByPostId(string, int, int) ([]*models.DBComment, int64, error)
	CountCommentsByPostId(string) (int64, error)
	DeleteComment(string) error
}
