package param

type LoginRequest struct {
	Code string `json:"code" validate:"required"`
}

type LoginResponse struct {
	Token string `json:"token" validate:"required"`
}
