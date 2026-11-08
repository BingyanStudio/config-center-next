package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/BingyanStudio/config-center-next/internal/model"
	"github.com/BingyanStudio/config-center-next/internal/utils/auth"
	"gorm.io/gorm"
)

func Login(code string) (*string, error) {
	in := struct {
		Code string `validate:"required"`
	}{Code: code}
	if err := validateInput(in); err != nil {
		return nil, err
	}
	token, err := auth.GetToken(code)
	if err != nil {
		return nil, &Error{Kind: KindUnauthenticated, Cause: err}
	}
	return token, nil
}

func CheckExternalAccess(ctx context.Context, appName string) error {
	app, err := model.GetApplicationByName(ctx, appName)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Error{Kind: KindForbidden, Message: "access denied", Cause: err}
	}
	if err != nil {
		return fmt.Errorf("failed to check external access: %w", err)
	}
	if !app.AllowExternal {
		return &Error{Kind: KindForbidden, Message: "access denied"}
	}
	return nil
}
