package main

import (
	"strconv"

	"github.com/Maga4441/CHECKPOINT-1/10-gin-student-by-index-route/students"
	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()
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
	r.Run()

}
