package oidc

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/BingyanStudio/config-center-next/internal/config"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-playground/errors/v5"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/oauth2"
)

type Claims struct {
	jwt.RegisteredClaims
	Nick string `json:"nick,omitempty"`
}

var (
	mu          sync.Mutex
	httpClient  *http.Client
	verifier    *oidc.IDTokenVerifier
	oauthConfig *oauth2.Config
)

func ensureOidcProvider(ctx context.Context) error {
	mu.Lock()
	defer mu.Unlock()

	if oauthConfig != nil {
		return nil
	}

	httpClient = &http.Client{Timeout: 5 * time.Second}

	discoveryCtx := oidc.ClientContext(ctx, httpClient)
	provider, err := oidc.NewProvider(discoveryCtx, config.C.OidcIssuer)
	if err != nil {
		return errors.Wrap(err, "failed to discover OIDC Provider")
	}

	keyCtx := oidc.ClientContext(ctx, httpClient)
	verifier = provider.VerifierContext(keyCtx, &oidc.Config{ClientID: config.C.OidcID})

	oauthConfig = &oauth2.Config{
		ClientID:     config.C.OidcID,
		ClientSecret: config.C.OidcSecret,
		RedirectURL:  config.C.OidcRedirectURL,
		Endpoint:     provider.Endpoint(),
	}

	return nil
}

func GetToken(ctx context.Context, code, codeVerifier string) (string, error) {
	if err := ensureOidcProvider(ctx); err != nil {
		return "", errors.Wrap(err, "failed to init OIDC Provider")
	}

	clientCtx := oidc.ClientContext(ctx, httpClient)

	token, err := oauthConfig.Exchange(clientCtx, code, oauth2.VerifierOption(codeVerifier))
	if err != nil {
		return "", errors.Wrap(err, "failed to exchange authorization code")
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		return "", fmt.Errorf("missing or invalid id_token")
	}

	idToken, err := verifier.Verify(clientCtx, rawIDToken)
	if err != nil {
		return "", errors.Wrap(err, "failed to verify ID token")
	}
	if idToken.Subject == "" {
		return "", fmt.Errorf("ID token subject is empty")
	}

	var nick struct {
		Nickname string `json:"nickname"`
	}
	if err := idToken.Claims(&nick); err != nil {
		return "", fmt.Errorf("failed to read nickname")
	}

	localToken := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		Subject:   idToken.Subject,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		Nick:      nick.Nickname,
	})

	result, err := localToken.SignedString(config.C.JwtSecret)
	if err != nil {
		return "", errors.Wrap(err, "failed to sign token")
	}
	return result, nil
}
