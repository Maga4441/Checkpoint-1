package main

import "fmt"

type Student struct {
	FirstName       string
	LastName        string
	Email           string
	Age             int
	PhoneNumber     string
	Country         string
	City            string
	Group           int
	ProgramLanguage string
	HasCar          bool
}

var St = Student{
	FirstName:       "Maga",
	LastName:        "Abdulhanov",
	Email:           "magainv18@gmail.com",
	Age:             22,
	PhoneNumber:     "8-963-595-10-93",
	Country:         "Russia",
	City:            "Grozny",
	Group:           5,
	ProgramLanguage: "Go",
	HasCar:          false,
}

func main() {

	fmt.Println(St)
}
