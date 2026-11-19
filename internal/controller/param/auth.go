package param

type LoginRequest struct {
	Code         string `json:"code"`
	CodeVerifier string `json:"code_verifier"`
}

type GetOidcConfigResponse struct {
	Authority   string `json:"authority"`
	RedirectUri string `json:"redirect_uri"`
	ClientId    string `json:"client_id"`
}
