package main

import (
	"net/http"
	"strconv"

	"github.com/Maga4441/CHECKPOINT-1/12-gin-students-post-validate-and-filter/students"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.GET("/students", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"students": students.Students,
		})
	})
}

func GetStudents(c *gin.Context) {
	city := c.Query("city")
	minAgeStr := c.Query("min_age")

	if city == "" && minAgeStr == "" {
		c.JSON(http.StatusOK, students.Students)
		return
	}

	var NewStudents []students.Student

	var minAge int
	var err error
	if minAgeStr != "" {
		minAge, err = strconv.Atoi(minAgeStr) // Atoi переводит "20" в число 20
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "min_age должен быть числом"})
			return
		}
	}

	for _, st := range students.Students {

		if city != "" && st.City != city {
			continue
		}

		if minAgeStr != "" && st.Age < minAge {
			continue
		}

		NewStudents = append(NewStudents, st)
	}

	c.JSON(http.StatusOK, NewStudents)
}
