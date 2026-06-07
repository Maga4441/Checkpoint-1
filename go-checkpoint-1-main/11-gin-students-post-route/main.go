package main

import (
	"strconv"

	"github.com/Maga4441/CHECKPOINT-1/11-gin-students-post-route/students"
	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()
	r.GET("/students", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"students": students.Students,
		})
	})

	r.GET("/student/:index", func(c *gin.Context) {
		indexSt := c.Param("index")
		index, err := strconv.Atoi(indexSt)
		if err != nil || index < 0 || index >= len(students.Students) {
			c.JSON(400, gin.H{
				"error": "Студент не найден",
			})
		}
		c.JSON(200, students.Students[index])

	})
	r.POST("/student", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Студент добавлен",
		})
	})
	r.Run()

}
