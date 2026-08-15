package rpc

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var ConfigCenter ConfigCenterClient

func DialInsecure(target string, opts ...grpc.DialOption) (*grpc.ClientConn, error) {
	base := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}
	return grpc.NewClient(target, append(base, opts...)...)
}

func NewInsecureClient(target string, opts ...grpc.DialOption) (ConfigCenterClient, *grpc.ClientConn, error) {
	conn, err := DialInsecure(target, opts...)
	if err != nil {
		return nil, nil, err
	}
	return NewConfigCenterClient(conn), conn, nil
}

func InitClient(target string) (*grpc.ClientConn, error) {
	client, conn, err := NewInsecureClient(target)
	if err != nil {
		return nil, err
	}
	ConfigCenter = client
	return conn, nil
}
