package services

import (
	"fmt"
	"github.com/dgrijalva/jwt-go"
	"github.com/test/blogs/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"time"
)

var TokenMap = make(map[string]string)

type UserService struct{}

func (s UserService) Register(user models.User) (bool, string) {
	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		fmt.Println("Error hashing password:", err)
		return false, "System error"
	}
	user.Password = string(hashedPassword)
	var existingUser models.User
	DB.Where("username = ?", user.Username).Find(&existingUser)
	if existingUser.ID != 0 {
		return false, "Username already exists"
	}
	DB.Where("email = ?", user.Email).Find(&existingUser)
	if existingUser.ID != 0 {
		return false, "Email already exists"
	}
	if err := DB.Create(&user).Error; err != nil {
		return false, "Failed to create user"
	}
	return true, "Success"
}

func (s UserService) Login(username string, password string) (bool, string) {
	var existingUser models.User
	DB.Where("username = ?", username).Find(&existingUser)
	if existingUser.ID == 0 {
		return false, "Username not exists"
	}

	if err := bcrypt.CompareHashAndPassword([]byte(existingUser.Password), []byte(password)); err != nil {
		return false, "Invalid username or password"
	}

	// 生成 JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":       existingUser.ID,
		"username": existingUser.Username,
		"email":    existingUser.Email,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	})
	tokenString, err := token.SignedString([]byte("abcdefg"))
	if err != nil {
		return false, "Failed to generate token"
	}
	// 保存token 到 map
	TokenMap[existingUser.Username] = tokenString
	return true, tokenString
}

func (s UserService) ParseToken(tokenString string) (bool, models.User) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte("abcdefg"), nil
	})
	var user models.User
	if err != nil {
		return false, user
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		id := int(claims["id"].(float64))
		username := claims["username"].(string)

		email := claims["email"].(string)

		// 判断token 是否一致
		existToken := TokenMap[username]
		if tokenString != existToken {
			return false, user
		}
		return true, models.User{
			Model: gorm.Model{
				ID: uint(id),
			},
			Username: username,
			Email:    email,
		}
	}
	return false, user
}

func (s UserService) Logout(tokenString string) (bool, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte("abcdefg"), nil
	})
	if err != nil {
		return false, err
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		username := claims["username"].(string)
		// 判断token 是否一致
		existToken := TokenMap[username]
		if tokenString == existToken {
			delete(TokenMap, username)
			return ok, nil
		}
	}
	return false, nil
}
