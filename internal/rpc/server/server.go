package rpcserver

import (
	"context"
	"net"

	"github.com/BingyanStudio/config-center-next/internal/event"
	"github.com/BingyanStudio/config-center-next/internal/service"
	"github.com/BingyanStudio/config-center-next/pkg/rpc"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
	config, err := service.GetCurrentConfig(ctx, req.ApplicationName, req.ConfigName)
	if err != nil {
		return nil, rpcError(err)
	}
	return &rpc.GetConfigResponse{Name: config.Name, Type: config.Type, Value: config.Value}, nil
}

func (s *ConfigCenterService) RestartApplication(ctx context.Context, req *rpc.RestartApplicationRequest) (*rpc.RestartApplicationResponse, error) {
	if err := service.RestartApplicationByName(ctx, req.ApplicationName); err != nil {
		return nil, rpcError(err)
	}
	return &rpc.RestartApplicationResponse{}, nil
}

func (s *ConfigCenterService) WatchConfig(req *rpc.WatchConfigRequest, stream rpc.ConfigCenter_WatchConfigServer) error {
	sub := event.Subscribe(req.ApplicationName, req.ConfigName)
	defer event.Unsubscribe(sub)

	snapshot, err := service.GetConfigSnapshot(stream.Context(), req.ApplicationName, req.ConfigName)
	if err != nil {
		return status.Error(codes.Internal, "failed to fetch current config")
	}
	if err := stream.Send(&rpc.ConfigChangeEvent{
		Name:    snapshot.ConfigName,
		Type:    snapshot.Type,
		Value:   snapshot.Value,
		Deleted: snapshot.Deleted,
	}); err != nil {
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
