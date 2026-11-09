package mcpserver

import (
	"context"

	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/mcpserver/protocol"
	"github.com/BingyanStudio/config-center-next/internal/service"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerVersions(server *mcpsdk.Server) {
	addTool(server, protocol.Tool("list_versions"), func(ctx context.Context, in protocol.ListVersionsArgs) (any, error) {
		return service.GetVersions(ctx, in.AppID, service.VersionListInput{
			Name:    in.Name,
			Options: param.ToListOptions(param.OrderParams{Order: in.Order}, param.PaginationParams{Offset: in.Offset, Limit: in.Limit}),
		})
	})
	addTool(server, protocol.Tool("create_version"), func(ctx context.Context, in protocol.CreateVersionArgs) (any, error) {
		return nil, service.CreateVersion(ctx, in.AppID, service.CreateVersionInput{
			Name:          in.Name,
			Comment:       in.Comment,
			FromVersionID: in.FromVersionID,
		})
	})
	addTool(server, protocol.Tool("get_version"), func(ctx context.Context, in protocol.VersionIDArgs) (any, error) {
		return service.GetVersion(ctx, in.AppID, in.VersionID)
	})
	addTool(server, protocol.Tool("update_version"), func(ctx context.Context, in protocol.UpdateVersionArgs) (any, error) {
		return nil, service.UpdateVersion(ctx, in.AppID, in.VersionID, service.UpdateVersionInput{
			Name:    in.Name,
			Comment: in.Comment,
		})
	})
	addTool(server, protocol.Tool("delete_version"), func(ctx context.Context, in protocol.VersionIDArgs) (any, error) {
		return nil, service.DeleteVersion(ctx, in.AppID, in.VersionID)
	})
}
