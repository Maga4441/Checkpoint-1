package main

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

var Stud = Student{
	FirstName:       "Islam",
	LastName:        "Islamov",
	Email:           "islam@gmail.com",
	Age:             56,
	PhoneNumber:     "8-922-465-26-07",
	Country:         "Russia",
	City:            "Grozny",
	Group:           5,
	ProgramLanguage: "Go",
	HasCar:          true,
}

func (s Student) Satus() string {
	if s.Age > 18 {
		return "Студент взрослый"
	} else {
		return "Программирование состарит тебя"
	}
}
func main() {
	Stud.Satus()
}
