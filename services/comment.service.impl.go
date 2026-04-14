package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/wpcodevo/golang-mongodb/models"
	"github.com/wpcodevo/golang-mongodb/utils"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type CommentServiceImpl struct {
	commentCollection *mongo.Collection
	postCollection    *mongo.Collection
	ctx               context.Context
}

func NewCommentService(commentCollection *mongo.Collection, postCollection *mongo.Collection, ctx context.Context) CommentService {
	return &CommentServiceImpl{commentCollection, postCollection, ctx}
}

func (c *CommentServiceImpl) CreateComment(comment *models.CreateCommentRequest) (*models.DBComment, error) {
	comment.Content = strings.TrimSpace(comment.Content)
	if comment.Content == "" {
		return nil, errors.New("comment content cannot be empty")
	}
	if len(comment.Content) > 500 {
		return nil, errors.New("comment content cannot exceed 500 characters")
	}

	postId, err := primitive.ObjectIDFromHex(comment.PostId)
	if err != nil {
		return nil, errors.New("invalid post ID")
	}

	var post *models.DBPost
	query := bson.M{"_id": postId}
	if err = c.postCollection.FindOne(c.ctx, query).Decode(&post); err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("post not found")
		}
		return nil, err
	}

	comment.CreatedAt = time.Now()
	comment.UpdatedAt = comment.CreatedAt
	res, err := c.commentCollection.InsertOne(c.ctx, comment)
	if err != nil {
		return nil, err
	}

	var newComment *models.DBComment
	query = bson.M{"_id": res.InsertedID}
	if err = c.commentCollection.FindOne(c.ctx, query).Decode(&newComment); err != nil {
		return nil, err
	}

	return newComment, nil
}

func (c *CommentServiceImpl) UpdateComment(id string, data *models.UpdateCommentRequest) (*models.DBComment, error) {
	data.Content = strings.TrimSpace(data.Content)
	if data.Content == "" {
		return nil, errors.New("comment content cannot be empty")
	}
	if len(data.Content) > 500 {
		return nil, errors.New("comment content cannot exceed 500 characters")
	}

	doc, err := utils.ToDoc(data)
	if err != nil {
		return nil, err
	}

	obId, _ := primitive.ObjectIDFromHex(id)
	query := bson.D{{Key: "_id", Value: obId}}
	update := bson.D{{Key: "$set", Value: doc}}
	res := c.commentCollection.FindOneAndUpdate(c.ctx, query, update, options.FindOneAndUpdate().SetReturnDocument(1))

	var updatedComment *models.DBComment
	if err := res.Decode(&updatedComment); err != nil {
		return nil, errors.New("no comment with that Id exists")
	}

	return updatedComment, nil
}

func (c *CommentServiceImpl) FindCommentById(id string) (*models.DBComment, error) {
	obId, _ := primitive.ObjectIDFromHex(id)

	query := bson.M{"_id": obId}

	var comment *models.DBComment

	if err := c.commentCollection.FindOne(c.ctx, query).Decode(&comment); err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("no document with that Id exists")
		}
		return nil, err
	}

	return comment, nil
}

func (c *CommentServiceImpl) FindCommentsByPostId(postId string, page int, limit int) ([]*models.DBComment, int64, error) {
	if page == 0 {
		page = 1
	}

	if limit == 0 {
		limit = 10
	}

	skip := (page - 1) * limit

	opt := options.FindOptions{}
	opt.SetLimit(int64(limit))
	opt.SetSkip(int64(skip))
	opt.SetSort(bson.M{"created_at": -1})

	query := bson.M{"postId": postId}

	total, err := c.commentCollection.CountDocuments(c.ctx, query)
	if err != nil {
		return nil, 0, err
	}

	cursor, err := c.commentCollection.Find(c.ctx, query, &opt)
	if err != nil {
		return nil, 0, err
	}

	defer cursor.Close(c.ctx)

	var comments []*models.DBComment

	for cursor.Next(c.ctx) {
		comment := &models.DBComment{}
		err := cursor.Decode(comment)

		if err != nil {
			return nil, 0, err
		}

		comments = append(comments, comment)
	}

	if err := cursor.Err(); err != nil {
		return nil, 0, err
	}

	if len(comments) == 0 {
		return []*models.DBComment{}, total, nil
	}

	return comments, total, nil
}

func (c *CommentServiceImpl) CountCommentsByPostId(postId string) (int64, error) {
	query := bson.M{"postId": postId}
	count, err := c.commentCollection.CountDocuments(c.ctx, query)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (c *CommentServiceImpl) DeleteComment(id string) error {
	obId, _ := primitive.ObjectIDFromHex(id)
	query := bson.M{"_id": obId}

	res, err := c.commentCollection.DeleteOne(c.ctx, query)
	if err != nil {
		return err
	}

	if res.DeletedCount == 0 {
		return errors.New("no document with that Id exists")
	}

	return nil
}
