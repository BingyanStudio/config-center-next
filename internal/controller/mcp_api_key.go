package controller

import (
	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/service"
	"github.com/BingyanStudio/config-center-next/internal/utils/oidc"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v5"
)

func GetMCPAPIKeys(c *echo.Context) error {
	ownerSub, err := currentUserSubject(c)
	if err != nil {
		return param.ServiceError(c, err)
	}
	keys, err := service.GetMCPAPIKeys(c.Request().Context(), ownerSub)
	if err != nil {
		return param.ServiceError(c, err)
	}
	resp := make([]param.MCPAPIKeyResponse, len(keys))
	for i, key := range keys {
		resp[i] = param.ToMCPAPIKeyResponse(key)
	}
	return param.Ok(c, resp)
}

func CreateMCPAPIKey(c *echo.Context) error {
	ownerSub, err := currentUserSubject(c)
	if err != nil {
		return param.ServiceError(c, err)
	}
	var req param.CreateMCPAPIKeyRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	key, secret, err := service.CreateMCPAPIKey(c.Request().Context(), ownerSub, service.CreateMCPAPIKeyInput{Name: req.Name})
	if err != nil {
		return param.ServiceError(c, err)
	}
	c.Response().Header().Set("Cache-Control", "no-store")
	return param.Ok(c, param.CreateMCPAPIKeyResponse{MCPAPIKeyResponse: param.ToMCPAPIKeyResponse(*key), Key: secret})
}

func DeleteMCPAPIKey(c *echo.Context) error {
	ownerSub, err := currentUserSubject(c)
	if err != nil {
		return param.ServiceError(c, err)
	}
	var req param.MCPAPIKeyPathParams
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := service.DeleteMCPAPIKey(c.Request().Context(), ownerSub, req.KeyID); err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, nil)
}

func currentUserSubject(c *echo.Context) (string, error) {
	token, ok := c.Get("user").(*jwt.Token)
	if !ok || token == nil || !token.Valid {
		return "", &service.Error{Kind: service.KindUnauthenticated, Message: "invalid user token"}
	}
	claims, ok := token.Claims.(*oidc.Claims)
	if !ok || claims == nil || claims.Subject == "" {
		return "", &service.Error{Kind: service.KindUnauthenticated, Message: "invalid user token"}
	}
	return claims.Subject, nil
}
