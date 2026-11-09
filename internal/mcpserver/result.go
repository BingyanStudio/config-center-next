package mcpserver

import (
	"context"
	"errors"

	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/service"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sirupsen/logrus"
)

func addTool[In any](server *mcpsdk.Server, tool *mcpsdk.Tool, run func(context.Context, In) (any, error)) {
	mcpsdk.AddTool(server, tool, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in In) (*mcpsdk.CallToolResult, param.Response, error) {
		data, err := run(ctx, in)
		if err == nil {
			return nil, param.Response{Code: 200, Message: "ok", Data: data}, nil
		}

		response := param.Response{Code: 500}
		var businessError *service.Error
		if errors.As(err, &businessError) {
			switch businessError.Kind {
			case service.KindInvalidArgument:
				response.Code = 400
			case service.KindNotFound:
				response.Code = 404
			case service.KindConflict:
				response.Code = 409
			case service.KindUnauthenticated:
				response.Code = 401
			case service.KindForbidden:
				response.Code = 403
			}
			if response.Code != 500 {
				response.Message = businessError.Message
			}
		}
		if response.Code == 500 {
			logrus.Error(err)
		}
		return &mcpsdk.CallToolResult{IsError: true}, response, nil
	})
}
