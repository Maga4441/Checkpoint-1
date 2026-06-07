package students

type Student struct {
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	PhoneNumber string `json:"phone_number"`
	Age         int    `json:"age"`
	Country     string `json:"country"`
	City        string `json:"city"`
}
