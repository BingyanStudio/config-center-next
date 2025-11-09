package param

type CreateApplicationRequest struct {
	Name    string `json:"name" validate:"required"`
	Comment string `json:"comment"`
}
