package mcpserver

import (
	"context"

	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/mcpserver/protocol"
	"github.com/BingyanStudio/config-center-next/internal/service"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerApplications(server *mcpsdk.Server) {
	addTool(server, protocol.Tool("list_applications"), func(ctx context.Context, in protocol.ListApplicationsArgs) (any, error) {
		applications, err := service.GetApplications(ctx, service.ApplicationListInput{
			Name:          in.Name,
			AllowExternal: in.AllowExternal,
			Options:       param.ToListOptions(param.OrderParams{Order: in.Order}, param.PaginationParams{Offset: in.Offset, Limit: in.Limit}),
		})
		if err != nil {
			return nil, err
		}
		result := make([]param.GetApplicationResponse, len(applications))
		for i, application := range applications {
			result[i] = *param.ToGetApplicationResponse(application)
		}
		return result, nil
	})
	addTool(server, protocol.Tool("create_application"), func(ctx context.Context, in protocol.CreateApplicationArgs) (any, error) {
		return nil, service.CreateApplication(ctx, service.CreateApplicationInput{
			Name:               in.Name,
			DefaultVersionName: in.DefaultVersionName,
			AllowExternal:      in.AllowExternal,
			K8sNamespace:       in.K8sNamespace,
			K8sDeployment:      in.K8sDeployment,
			Comment:            in.Comment,
		})
	})
	addTool(server, protocol.Tool("get_application"), func(ctx context.Context, in protocol.ApplicationIDArgs) (any, error) {
		application, err := service.GetApplication(ctx, in.AppID)
		if err != nil {
			return nil, err
		}
		return param.ToGetApplicationResponse(*application), nil
	})
	addTool(server, protocol.Tool("update_application"), func(ctx context.Context, in protocol.UpdateApplicationArgs) (any, error) {
		return nil, service.UpdateApplication(ctx, in.AppID, service.UpdateApplicationInput{
			Name:             in.Name,
			CurrentVersionID: in.CurrentVersionID,
			AllowExternal:    in.AllowExternal,
			K8sNamespace:     in.K8sNamespace,
			K8sDeployment:    in.K8sDeployment,
			Comment:          in.Comment,
		})
	})
	addTool(server, protocol.Tool("delete_application"), func(ctx context.Context, in protocol.ApplicationIDArgs) (any, error) {
		return nil, service.DeleteApplication(ctx, in.AppID)
	})
	addTool(server, protocol.Tool("restart_application"), func(ctx context.Context, in protocol.ApplicationIDArgs) (any, error) {
		return nil, service.RestartApplication(ctx, in.AppID)
	})
}
