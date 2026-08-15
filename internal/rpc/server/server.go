package rpcserver

import (
	"context"
	"net"

	"github.com/BingyanStudio/config-center-next/internal/event"
	"github.com/BingyanStudio/config-center-next/internal/model"
	"github.com/BingyanStudio/config-center-next/internal/utils/k8s"
	"github.com/BingyanStudio/config-center-next/pkg/rpc"
	"github.com/go-playground/errors/v5"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

func InitRPCServer() error {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		return err
	}
	g := grpc.NewServer()
	rpc.RegisterConfigCenterServer(g, &ConfigCenterService{})
	logrus.Info("gRPC listening on :50051")

	go func() {
		if err := g.Serve(lis); err != nil {
			logrus.Fatalf("gRPC server failed: %v", err)
		}
	}()

	return nil
}

type ConfigCenterService struct {
	rpc.UnimplementedConfigCenterServer
}

func (s *ConfigCenterService) GetConfig(ctx context.Context, req *rpc.GetConfigRequest) (*rpc.GetConfigResponse, error) {
	app, err := model.GetApplicationByName(ctx, req.ApplicationName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return nil, status.Error(codes.NotFound, "application not exist")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "")
	}

	currentVersion, err := model.GetVersionByID(ctx, *app.CurrentVersionID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return nil, status.Error(codes.NotFound, "version not exist")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "")
	}

	config, err := model.GetVersionConfigByName(ctx, currentVersion.ID, req.ConfigName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return nil, status.Error(codes.NotFound, "config not exist")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "")
	}

	return &rpc.GetConfigResponse{Name: config.Name, Type: config.Type, Value: config.Value}, nil
}

func (s *ConfigCenterService) RestartApplication(ctx context.Context, req *rpc.RestartApplicationRequest) (*rpc.RestartApplicationResponse, error) {
	app, err := model.GetApplicationByName(ctx, req.ApplicationName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return nil, status.Error(codes.NotFound, "application not exist")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "")
	}

	if app.K8sNamespace == "" || app.K8sDeployment == "" {
		return nil, status.Error(codes.InvalidArgument, "application is not associated with a k8s deployment")
	}

	err = k8s.RestartDeployment(ctx, app.K8sNamespace, app.K8sDeployment)
	if err != nil {
		return nil, status.Error(codes.Internal, "")
	}

	return &rpc.RestartApplicationResponse{}, nil
}

func (s *ConfigCenterService) WatchConfig(req *rpc.WatchConfigRequest, stream rpc.ConfigCenter_WatchConfigServer) error {
	sub := event.Subscribe(req.ApplicationName, req.ConfigName)
	defer event.Unsubscribe(sub)

	snapshot, err := currentConfigEvent(stream.Context(), req.ApplicationName, req.ConfigName)
	if err != nil {
		return status.Error(codes.Internal, "failed to fetch current config")
	}
	if err := stream.Send(snapshot); err != nil {
		return err
	}

	ctx := stream.Context()
	for {
		select {
		case <-ctx.Done():
			return nil
		case change, ok := <-sub.Ch:
			if !ok {
				return nil
			}
			if err := stream.Send(&rpc.ConfigChangeEvent{
				Name:    change.ConfigName,
				Type:    change.Type,
				Value:   change.Value,
				Deleted: change.Deleted,
			}); err != nil {
				return err
			}
		}
	}
}

func currentConfigEvent(ctx context.Context, appName, configName string) (*rpc.ConfigChangeEvent, error) {
	deleted := &rpc.ConfigChangeEvent{Name: configName, Deleted: true}

	app, err := model.GetApplicationByName(ctx, appName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return deleted, nil
	}
	if err != nil {
		return nil, err
	}
	if app.CurrentVersionID == nil {
		return deleted, nil
	}
	currentVersion, err := model.GetVersionByID(ctx, *app.CurrentVersionID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return deleted, nil
	}
	if err != nil {
		return nil, err
	}
	config, err := model.GetVersionConfigByName(ctx, currentVersion.ID, configName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return deleted, nil
	}
	if err != nil {
		return nil, err
	}
	return &rpc.ConfigChangeEvent{Name: config.Name, Type: config.Type, Value: config.Value}, nil
}
