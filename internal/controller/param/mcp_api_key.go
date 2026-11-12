package param

import (
	"time"

	"github.com/BingyanStudio/config-center-next/internal/model"
)

type CreateMCPAPIKeyRequest struct {
	Name string `json:"name"`
}

type MCPAPIKeyPathParams struct {
	KeyID uint `param:"key_id"`
}

type MCPAPIKeyResponse struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateMCPAPIKeyResponse struct {
	MCPAPIKeyResponse
	Key string `json:"key"`
}

func ToMCPAPIKeyResponse(key model.MCPAPIKey) MCPAPIKeyResponse {
	return MCPAPIKeyResponse{ID: key.ID, Name: key.Name, CreatedAt: key.CreatedAt}
}
