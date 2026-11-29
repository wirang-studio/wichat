package grpc

import (
	"context"

	chatv1 "github.com/wichat/wichat/backend/wi-shared/models/gen/chat/v1"
)

// Server is the general gRPC delivery (operational RPCs).
type Server interface {
	chatv1.GeneralServiceServer
}

type server struct {
	chatv1.UnimplementedGeneralServiceServer
	serviceName string
	status      func() chatv1.ServingStatus
}

// NewServer binds operational handlers for the given process name.
// status reports live dependency health; when nil it defaults to SERVING
// (the previous behaviour, for callers without a probe).
func NewServer(serviceName string, status func() chatv1.ServingStatus) Server {
	if status == nil {
		status = func() chatv1.ServingStatus { return chatv1.ServingStatus_SERVING_STATUS_SERVING }
	}
	return &server{serviceName: serviceName, status: status}
}

func (s *server) Health(context.Context, *chatv1.HealthRequest) (*chatv1.HealthResponse, error) {
	return &chatv1.HealthResponse{
		Status:  s.status(),
		Service: s.serviceName,
	}, nil
}
