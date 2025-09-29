package services

import (
	"github.com/test/blogs/models"
	"github.com/test/blogs/request"
)

type CommentService struct {
}

func (s CommentService) CreateComment(request request.CreateCommentRequest) bool {
	DB.Create(&models.Comment{
		Content: request.Content,
		UserID:  request.UserId,
		PostID:  request.PostId,
	})
	return true
}

func (s CommentService) GetCommentByPostId(request request.GetCommentByPostIdRequest) interface{} {
	var comments []models.Comment
	DB.Preload("User").Preload("Post").Preload("Post.User").Where("post_id = ?", request.PostId).Find(&comments)
	return comments
}
