package mcpserver

import (
	"context"

	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/mcpserver/protocol"
	"github.com/BingyanStudio/config-center-next/internal/service"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerSchemas(server *mcpsdk.Server) {
	addTool(server, protocol.Tool("list_schemas"), func(ctx context.Context, in protocol.ListSchemasArgs) (any, error) {
		return service.GetSchemas(ctx, in.AppID, service.SchemaListInput{
			Name:    in.Name,
			Options: param.ToListOptions(param.OrderParams{Order: in.Order}, param.PaginationParams{Offset: in.Offset, Limit: in.Limit}),
		})
	})
	addTool(server, protocol.Tool("create_schema"), func(ctx context.Context, in protocol.CreateSchemaArgs) (any, error) {
		return nil, service.CreateSchema(ctx, in.AppID, service.CreateSchemaInput{
			Name:    in.Name,
			Value:   in.Value,
			Comment: in.Comment,
		})
	})
	addTool(server, protocol.Tool("get_schema"), func(ctx context.Context, in protocol.SchemaIDArgs) (any, error) {
		return service.GetSchema(ctx, in.AppID, in.SchemaID)
	})
	addTool(server, protocol.Tool("update_schema"), func(ctx context.Context, in protocol.UpdateSchemaArgs) (any, error) {
		return nil, service.UpdateSchema(ctx, in.AppID, in.SchemaID, service.UpdateSchemaInput{
			Name:    in.Name,
			Value:   in.Value,
			Comment: in.Comment,
		})
	})
	addTool(server, protocol.Tool("delete_schema"), func(ctx context.Context, in protocol.SchemaIDArgs) (any, error) {
		return nil, service.DeleteSchema(ctx, in.AppID, in.SchemaID)
	})
}
