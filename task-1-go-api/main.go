package main

import "github.com/gin-gonic/gin"

func main() {
	r := gin.Default()

	r.Use(LoggerMiddleware())

	r.GET("/ping", PingHandler)
	r.POST("/user", CreateUser)
	r.GET("/user/:id", GetUser)

	r.Run(":8080")
}
