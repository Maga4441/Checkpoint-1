package main

import (
	"github.com/Maga4441/CHECKPOINT-1/09-gin-students-route/students"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.GET("/students", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"students": students.Students,
		})
	})
	r.Run()
}
