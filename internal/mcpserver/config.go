package mcpserver

import (
	"context"

	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/mcpserver/protocol"
	"github.com/BingyanStudio/config-center-next/internal/service"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerConfigs(server *mcpsdk.Server) {
	addTool(server, protocol.Tool("list_configs"), func(ctx context.Context, in protocol.ListConfigsArgs) (any, error) {
		configs, err := service.GetConfigs(ctx, in.AppID, in.VersionID, service.ConfigListInput{
			Name:    in.Name,
			Type:    in.Type,
			Options: param.ToListOptions(param.OrderParams{Order: in.Order}, param.PaginationParams{Offset: in.Offset, Limit: in.Limit}),
		})
		if err != nil {
			return nil, err
		}
		result := make([]param.GetConfigResponse, len(configs))
		for i, config := range configs {
			result[i] = *param.ToGetConfigResponse(config)
		}
		return result, nil
	})
	addTool(server, protocol.Tool("create_config"), func(ctx context.Context, in protocol.CreateConfigArgs) (any, error) {
		return nil, service.CreateConfig(ctx, in.AppID, in.VersionID, service.CreateConfigInput{
			Name:     in.Name,
			Type:     in.Type,
			Value:    in.Value,
			SchemaID: in.SchemaID,
			Comment:  in.Comment,
		})
	})
	addTool(server, protocol.Tool("get_config"), func(ctx context.Context, in protocol.ConfigIDArgs) (any, error) {
		config, err := service.GetConfig(ctx, in.AppID, in.VersionID, in.ConfigID)
		if err != nil {
			return nil, err
		}
		return param.ToGetConfigResponse(*config), nil
	})
	addTool(server, protocol.Tool("update_config"), func(ctx context.Context, in protocol.UpdateConfigArgs) (any, error) {
		return nil, service.UpdateConfig(ctx, in.AppID, in.VersionID, in.ConfigID, service.UpdateConfigInput{
			Name:     in.Name,
			Type:     in.Type,
			Value:    in.Value,
			SchemaID: in.SchemaID,
			Comment:  in.Comment,
		})
	})
	addTool(server, protocol.Tool("delete_config"), func(ctx context.Context, in protocol.ConfigIDArgs) (any, error) {
		return nil, service.DeleteConfig(ctx, in.AppID, in.VersionID, in.ConfigID)
	})
}
