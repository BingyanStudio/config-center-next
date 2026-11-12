package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"

	"github.com/BingyanStudio/config-center-next/internal/model"
	"gorm.io/gorm"
)

func CreateMCPAPIKey(ctx context.Context, ownerSub string, in CreateMCPAPIKeyInput) (*model.MCPAPIKey, string, error) {
	if ownerSub == "" {
		return nil, "", &Error{Kind: KindUnauthenticated, Message: "invalid user token"}
	}
	in.Name = strings.TrimSpace(in.Name)
	if err := validateInput(in); err != nil {
		return nil, "", err
	}

	var random [48]byte
	if _, err := rand.Read(random[:]); err != nil {
		return nil, "", err
	}
	var secret [67]byte
	copy(secret[:], "sk-")
	base64.RawURLEncoding.Encode(secret[3:], random[:])
	hash := sha256.Sum256(secret[:])
	key := model.MCPAPIKey{OwnerSub: ownerSub, Name: in.Name, KeyHash: hash[:]}
	if err := model.CreateMCPAPIKey(ctx, &key); err != nil {
		return nil, "", err
	}
	return &key, string(secret[:]), nil
}

func GetMCPAPIKeys(ctx context.Context, ownerSub string) ([]model.MCPAPIKey, error) {
	if ownerSub == "" {
		return nil, &Error{Kind: KindUnauthenticated, Message: "invalid user token"}
	}
	return model.GetMCPAPIKeys(ctx, ownerSub)
}

func DeleteMCPAPIKey(ctx context.Context, ownerSub string, keyID uint) error {
	if ownerSub == "" {
		return &Error{Kind: KindUnauthenticated, Message: "invalid user token"}
	}
	if keyID == 0 {
		return &Error{Kind: KindInvalidArgument, Message: "invalid API key ID"}
	}
	err := model.DeleteMCPAPIKey(ctx, ownerSub, keyID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Error{Kind: KindNotFound, Message: "API key not found"}
	}
	return err
}

func AuthenticateMCPAPIKey(ctx context.Context, rawKey string) error {
	if len(rawKey) != 67 || !strings.HasPrefix(rawKey, "sk-") {
		return &Error{Kind: KindUnauthenticated, Message: "invalid API key"}
	}
	hash := sha256.Sum256([]byte(rawKey))
	err := model.CheckMCPAPIKeyHash(ctx, hash[:])
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Error{Kind: KindUnauthenticated, Message: "invalid API key"}
	}
	return err
}
