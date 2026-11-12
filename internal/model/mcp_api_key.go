package model

import (
	"context"
	"time"

	"github.com/go-playground/errors/v5"
	"gorm.io/gorm"
)

type MCPAPIKey struct {
	ID        uint      `json:"id" gorm:"primarykey"`
	CreatedAt time.Time `json:"created_at"`
	OwnerSub  string    `json:"-" gorm:"not null;index"`
	Name      string    `json:"name" gorm:"type:varchar(256);not null"`
	KeyHash   []byte    `json:"-" gorm:"type:bytea;not null;uniqueIndex"`
}

func GetMCPAPIKeys(ctx context.Context, ownerSub string) ([]MCPAPIKey, error) {
	keys, err := gorm.G[MCPAPIKey](db).Where("owner_sub = ?", ownerSub).Order("id DESC").Find(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get API keys")
	}
	return keys, nil
}

func CreateMCPAPIKey(ctx context.Context, key *MCPAPIKey) error {
	if err := gorm.G[MCPAPIKey](db).Create(ctx, key); err != nil {
		return errors.Wrap(err, "failed to create API key")
	}
	return nil
}

func CheckMCPAPIKeyHash(ctx context.Context, keyHash []byte) error {
	_, err := gorm.G[MCPAPIKey](db).Select("id").Where("key_hash = ?", keyHash).First(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to authenticate API key")
	}
	return nil
}

func DeleteMCPAPIKey(ctx context.Context, ownerSub string, keyID uint) error {
	rows, err := gorm.G[MCPAPIKey](db).Where("id = ? AND owner_sub = ?", keyID, ownerSub).Delete(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to delete API key")
	}
	if rows == 0 {
		return errors.Wrap(gorm.ErrRecordNotFound, "API key not found")
	}
	return nil
}
