package auth

import (
	"fmt"
	"time"

	"github.com/BingyanStudio/config-center-next/internal/config"
	"github.com/BingyanStudio/oidc-cli/oidc"
	"github.com/go-playground/errors/v5"
	"github.com/golang-jwt/jwt/v5"
)

var oidcClient oidc.Client

type Claims struct {
	jwt.RegisteredClaims
	Nick string `json:"nick,omitempty"`
}

func init() {
	oidcClient = oidc.NewClient(&oidc.Config{
		ClientID:     config.C.OidcID,
		ClientSecret: config.C.OidcSecret,
		RedirectURL:  config.C.OidcRedirectURL,
	})
}

func GetToken(code string) (*string, error) {
	tokens, err := oidcClient.RetrieveTokens(code)
	if err != nil {
		return nil, errors.Wrap(err, "failed to retrieve tokens")
	}

	if tokens.IDTokenClaims.Audience != config.C.OidcID {
		return nil, fmt.Errorf("unexpected audience: %s", tokens.IDTokenClaims.Audience)
	}

	claims := Claims{
		Subject:   tokens.IDTokenClaims.Subject,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
	}
	if tokens.IDTokenClaims.UserinfoClaims != nil {
		claims.Nick = tokens.IDTokenClaims.Nickname
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	res, err := token.SignedString(config.C.JwtSecret)
	if err != nil {
		return nil, errors.Wrap(err, "failed to sign token")
	}

	return &res, nil
}
