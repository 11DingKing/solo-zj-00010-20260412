package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CreateCommentRequest struct {
	PostId    string    `json:"postId" bson:"postId" binding:"required"`
	Content   string    `json:"content" bson:"content" binding:"required,max=500"`
	User      string    `json:"user" bson:"user" binding:"required"`
	CreatedAt time.Time `json:"created_at,omitempty" bson:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty" bson:"updated_at,omitempty"`
}

type DBComment struct {
	Id        primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	PostId    string             `json:"postId,omitempty" bson:"postId,omitempty"`
	Content   string             `json:"content,omitempty" bson:"content,omitempty"`
	User      string             `json:"user,omitempty" bson:"user,omitempty"`
	CreatedAt time.Time          `json:"created_at,omitempty" bson:"created_at,omitempty"`
	UpdatedAt time.Time          `json:"updated_at,omitempty" bson:"updated_at,omitempty"`
}

type UpdateCommentRequest struct {
	Content   string    `json:"content,omitempty" bson:"content,omitempty" binding:"max=500"`
	UpdatedAt time.Time `json:"updated_at,omitempty" bson:"updated_at,omitempty"`
}

type CommentResponse struct {
	Id        primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	PostId    string             `json:"postId,omitempty" bson:"postId,omitempty"`
	Content   string             `json:"content,omitempty" bson:"content,omitempty"`
	User      string             `json:"user,omitempty" bson:"user,omitempty"`
	CreatedAt time.Time          `json:"created_at,omitempty" bson:"created_at,omitempty"`
	UpdatedAt time.Time          `json:"updated_at,omitempty" bson:"updated_at,omitempty"`
}
