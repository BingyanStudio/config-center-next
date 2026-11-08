package rpcserver

import (
	"errors"

	"github.com/BingyanStudio/config-center-next/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func rpcError(err error) error {
	if err == nil {
		return nil
	}
	var businessError *service.Error
	if errors.As(err, &businessError) {
		var code codes.Code
		switch businessError.Kind {
		case service.KindInvalidArgument:
			code = codes.InvalidArgument
		case service.KindNotFound:
			code = codes.NotFound
		case service.KindConflict:
			code = codes.AlreadyExists
		case service.KindUnauthenticated:
			code = codes.Unauthenticated
		case service.KindForbidden:
			code = codes.PermissionDenied
		default:
			return status.Error(codes.Internal, "")
		}
		return status.Error(code, businessError.Message)
	}
	return status.Error(codes.Internal, "")
}
