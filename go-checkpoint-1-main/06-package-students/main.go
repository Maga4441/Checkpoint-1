package main

import (
	"fmt"

	"github.com/Maga4441/CHECKPOINT-1/06-package-students/students"
)

func main() {

	for _, s := range students.Students {
		fmt.Printf("%s: %s\n", s.FirstName, s.Satus())
	}
}
