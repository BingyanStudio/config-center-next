package service

import "github.com/go-playground/validator/v10"

var inputValidator = validator.New()

func validateInput(in any) error {
	if err := inputValidator.Struct(in); err != nil {
		return &Error{Kind: KindInvalidArgument, Cause: err}
	}
	return nil
}
