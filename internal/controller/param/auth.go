package param

type LoginRequest struct {
	Code         string `json:"code"`
	CodeVerifier string `json:"code_verifier"`
}
