package main

import (
	"github.com/gin-gonic/gin"
	"github.com/test/blogs/controller"
	"github.com/test/blogs/services"
)

func main() {
	services.Connect()

	router := gin.Default()
	controller.UserControllerInit(router)
	controller.PostControllerInit(router)
	controller.CommentControllerInit(router)
	err := router.Run(":8080")
	if err != nil {
		panic(err)
	}
}
