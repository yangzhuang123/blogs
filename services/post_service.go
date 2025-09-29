package services

import (
	"github.com/test/blogs/models"
	"github.com/test/blogs/request"
	"time"
)

type PostService struct {
}

func (s PostService) CreatePost(title, content string, userId int) bool {
	var post models.Post
	post.Title = title
	post.Content = content
	post.UserId = userId
	post.CreatedAt = time.Now()
	post.UpdatedAt = time.Now()
	DB.Create(&post)
	return true
}

func (s PostService) DetailPost(id int) models.Post {
	var post models.Post
	DB.Preload("User").Where("id = ?", id).First(&post)
	return post
}

func (s PostService) DeletePost(id int, userId int) bool {
	//根据id查询帖子
	var post models.Post
	DB.Where("id = ?", id).First(&post)
	if post.ID == 0 {
		return false
	}
	//判断用户是否是帖子的作者
	if post.UserId != userId {
		return false
	}
	return DB.Where("id = ?", id).Where("user_id = ?", userId).Delete(&models.Post{}).Error == nil
}

func (s PostService) UpdatePost(request request.UpdatePostRequest, userId int) bool {
	var post models.Post
	DB.Where("id = ?", request.Id).Find(&post)
	//判断post是否存在
	if post.ID == 0 {
		return false
	}
	//判断用户是否是作者
	if post.UserId != userId {
		return false
	}
	//更新post
	DB.Model(&post).Where("id=?", post.ID).Update("title", request.Title).Update("content", request.Content).Update("updated_at", time.Now())
	return true
}

func (s PostService) ListPost(pageNo int, pageSize int) []models.Post {
	var posts []models.Post
	DB.Limit(pageSize).Offset((pageNo - 1) * pageSize).Find(&posts)
	return posts
}
