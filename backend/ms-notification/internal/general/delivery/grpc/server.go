package grpc

import (
	"context"

	notificationv1 "github.com/wichat/wichat/backend/wi-shared/models/gen/notification/v1"
)

// Server is the general gRPC delivery (operational RPCs).
type Server interface {
	notificationv1.GeneralServiceServer
}

type server struct {
	notificationv1.UnimplementedGeneralServiceServer
	serviceName string
	status      func() notificationv1.ServingStatus
}

// NewServer binds operational handlers for the given process name.
// status reports live health; when nil it defaults to SERVING
// (the previous behaviour, for callers without a probe).
func NewServer(serviceName string, status func() notificationv1.ServingStatus) Server {
	if status == nil {
		status = func() notificationv1.ServingStatus { return notificationv1.ServingStatus_SERVING_STATUS_SERVING }
	}
	return &server{serviceName: serviceName, status: status}
}

func (s *server) Health(context.Context, *notificationv1.HealthRequest) (*notificationv1.HealthResponse, error) {
	return &notificationv1.HealthResponse{
		Status:  s.status(),
		Service: s.serviceName,
	}, nil
}
