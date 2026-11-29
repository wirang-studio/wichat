package grpc

import (
	"context"

	userv1 "github.com/wichat/wichat/backend/wi-shared/models/gen/user/v1"
)

// Server is the general gRPC delivery (operational RPCs).
type Server interface {
	userv1.GeneralServiceServer
}

type server struct {
	userv1.UnimplementedGeneralServiceServer
	serviceName string
	status      func() userv1.ServingStatus
}

// NewServer binds operational handlers for the given process name (e.g. "ms-user").
// status reports live dependency health; when nil it defaults to SERVING
// (the previous behaviour, for callers without a probe).
func NewServer(serviceName string, status func() userv1.ServingStatus) Server {
	if status == nil {
		status = func() userv1.ServingStatus { return userv1.ServingStatus_SERVING_STATUS_SERVING }
	}
	return &server{serviceName: serviceName, status: status}
}

func (s *server) Health(context.Context, *userv1.HealthRequest) (*userv1.HealthResponse, error) {
	return &userv1.HealthResponse{
		Status:  s.status(),
		Service: s.serviceName,
	}, nil
}
