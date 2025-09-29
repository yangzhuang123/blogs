package models

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username string `db:"username" json:"username"`
	Password string `db:"password" json:"password"  gorm:"not null;unique"`
	Email    string `db:"email"  json:"email" gorm:"not null;index"`
}

type Post struct {
	gorm.Model
	Title   string `db:"title" json:"title" gorm:"not null"`
	Content string `db:"content" json:"content" gorm:"not null"`
	UserId  int    `db:"user_id" json:"user_id" gorm:"not null;index"`
	User    User   `gorm:"foreignkey:UserId" json:"author"` // 添加用户关联
}

// Comment 评论
type Comment struct {
	gorm.Model
	Content string `db:"content" json:"content" gorm:"not null"`
	UserID  uint
	User    User
	PostID  uint
	Post    Post
}
