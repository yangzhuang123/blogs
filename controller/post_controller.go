package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/test/blogs/request"
	"github.com/test/blogs/services"
)

type PostController struct {
}

func PostControllerInit(r *gin.Engine) {
	post := r.Group("/post")
	{
		post.POST("/create", AuthMiddleware(), CreatePost)
		post.POST("/list", AuthMiddleware(), ListPost)
		post.POST("/detail", AuthMiddleware(), DetailPost)
		post.DELETE("/delete", AuthMiddleware(), DeletePost)
		post.PUT("/update", AuthMiddleware(), UpdatePost)
	}
}

// CreatePost 创建帖子
func CreatePost(c *gin.Context) {
	var req request.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, gin.H{
			"code": 400,
			"msg":  "参数错误",
		})
		return
	}
	userId, _ := c.Get("userId")
	id := (int)(userId.(uint))
	ok := services.PostService{}.CreatePost(req.Title, req.Content, id)
	if ok {
		c.JSON(200, gin.H{
			"code": 200,
			"msg":  "创建成功",
		})
	} else {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "创建失败",
		})
	}
}

// DetailPost 获取帖子详情
func DetailPost(c *gin.Context) {
	var req request.IdRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, gin.H{
			"code": 400,
			"msg":  "参数错误",
		})
		return
	}
	post := services.PostService{}.DetailPost(req.Id)
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "获取成功",
		"data": post,
	})

}

// DeletePost 删除帖子
func DeletePost(c *gin.Context) {
	var req request.IdRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, gin.H{
			"code": 400,
			"msg":  "参数错误",
		})
		return
	}
	userId, _ := c.Get("userId")
	id := (int)(userId.(uint))
	ok := services.PostService{}.DeletePost(req.Id, id)
	if ok {
		c.JSON(200, gin.H{
			"code": 200,
			"msg":  "删除成功",
		})
	} else {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "删除失败",
		})
	}
}

// ListPost 获取帖子列表
func ListPost(c *gin.Context) {
	var req request.ListPostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, gin.H{
			"code": 400,
			"msg":  "参数错误",
		})
		return
	}
	posts := services.PostService{}.ListPost(req.PageNo, req.PageSize)
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "获取成功",
		"data": posts,
	})
}

// UpdatePost 修改帖子
func UpdatePost(c *gin.Context) {
	var req request.UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, gin.H{
			"code": 400,
			"msg":  "参数错误",
		})
		return
	}
	userId, _ := c.Get("userId")
	id := (int)(userId.(uint))
	ok := services.PostService{}.UpdatePost(req, id)
	if ok {
		c.JSON(200, gin.H{
			"code": 200,
			"msg":  "修改成功",
		})
	} else {
		c.JSON(200, gin.H{
			"code": 400,
			"msg":  "修改失败",
		})

	}
}
