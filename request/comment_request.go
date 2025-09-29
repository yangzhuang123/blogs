package request

type CreateCommentRequest struct {
	Content string `json:"content" binding:"required"`
	UserId  uint   `json:"userId"`
	PostId  uint   `json:"postId" binding:"required"`
}

type GetCommentByPostIdRequest struct {
	PostId uint `json:"postId" binding:"required"`
}
