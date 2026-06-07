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

var Students = []Student{
	{FirstName: "Maga", LastName: "Abdulhanov", PhoneNumber: "8-963-595-10-92", Country: "Russia", Group: 5, ProgramLanguage: "Go", HasCar: false, Age: 22, City: "Urus-Martan", Email: "maga@gmail.com"},
	{FirstName: "Ali", LastName: "Aliev", PhoneNumber: "8-928-874-56-35", Country: "Russia", Group: 5, ProgramLanguage: "Go", HasCar: true, Age: 18, City: "Gehi", Email: "ali13@gmail.com"},
	{FirstName: "Ibragim", LastName: "Ibragimov", PhoneNumber: "8-932-621-89-75", Country: "Russia", Group: 5, ProgramLanguage: "Go", HasCar: true, Age: 20, City: "Shali", Email: "ibragim@gmail.com"},
}

func (s Student) Satus() string {

	if s.Age > 18 {
		return "Студент взрослый"
	} else {
		return "Программирование состарит тебя"
	}
}
func main() {
	for _, v := range Students {

		fmt.Printf("%s: %s\n", v.FirstName, v.Satus())
	}
}
