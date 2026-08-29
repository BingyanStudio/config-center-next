.PHONY: proto

export PATH := $(shell go env GOPATH)/bin:$(PATH)

proto:
	protoc \
		--go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		pkg/rpc/config_center.proto
