package students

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

func (s Student) Satus() string {

	if s.Age > 18 {
		return "Студент взрослый"
	} else {
		return "Программирование состарит тебя"
	}
}
