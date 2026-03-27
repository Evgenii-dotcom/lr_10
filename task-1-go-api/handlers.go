package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

var users = make(map[string]User)

func PingHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "pong"})
}

func CreateUser(c *gin.Context) {
	var user User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	users[user.ID] = user
	c.JSON(http.StatusOK, user)
}

func GetUser(c *gin.Context) {
	id := c.Param("id")

	user, ok := users[id]
	if !ok {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}

	c.JSON(200, user)
}