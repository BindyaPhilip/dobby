type SignUpRequest struct {
	Name string `json:"name"`
	PhoneNumber string `json:"phoneNumber"`
	Email string `json:"email"`
	Password string `json:"password"`
	Role string `json:"role"`
}


type LoginRequest struct {
	Identifier string `json:"identifier"`
	Password string `json:"password"`
}

type AccountActivationRequest struct {
	Code string `json:"code"`
}