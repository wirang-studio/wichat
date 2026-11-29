package server

import (
	"context"
	"sync"
	"time"

	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
	msgrpc "github.com/wichat/wichat/backend/wi-shared/microservices/utils/grpc"
	notificationv1 "github.com/wichat/wichat/backend/wi-shared/models/gen/notification/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

// probeInterval is how often dependency health is re-checked.
const probeInterval = 10 * time.Second

// probeTimeout bounds a single dependency health check.
const probeTimeout = 3 * time.Second

// healthProbe tracks whether the service is ready and mirrors that state
// into the standard gRPC health service and the custom General.Health RPC.
// It starts NOT_SERVING until the first check passes.
//
// ms-notification has no hard upstream dependency at serve time: SMTP is
// only dialled per send (its credentials are validated at startup — see
// config.Validate), so the probe is constructed with a nil check and
// reports SERVING once the process is up. If a hard dependency is added
// later, pass a check function here instead of nil.
type healthProbe struct {
	mu      sync.RWMutex
	serving bool
	srv     *health.Server
	check   func(context.Context) error
}

func newHealthProbe(check func(context.Context) error, srv *health.Server) *healthProbe {
	return &healthProbe{srv: srv, check: check}
}

// isServing reports the last probe result.
func (p *healthProbe) isServing() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.serving
}

// servingStatus maps the probe result onto the General.Health enum.
func (p *healthProbe) servingStatus() notificationv1.ServingStatus {
	if p.isServing() {
		return notificationv1.ServingStatus_SERVING_STATUS_SERVING
	}
	return notificationv1.ServingStatus_SERVING_STATUS_NOT_SERVING
}

func (p *healthProbe) setServing(v bool) {
	p.mu.Lock()
	p.serving = v
	p.mu.Unlock()
	if v {
		p.srv.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	} else {
		p.srv.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	}
}

// probeOnce runs a single bounded check and records the result.
func (p *healthProbe) probeOnce(ctx context.Context) {
	if p.check == nil {
		p.setServing(true)
		return
	}
	cctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	p.setServing(p.check(cctx) == nil)
}

// start runs the first probe immediately, then re-probes every interval
// until ctx ends.
func (p *healthProbe) start(ctx context.Context) {
	p.probeOnce(ctx)
	t := time.NewTicker(probeInterval)
	go func() {
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				p.probeOnce(ctx)
			}
		}
	}()
}

func newGRPCServer(ctx context.Context, log logger.Logger, internalToken string, check func(context.Context) error) (*grpc.Server, *healthProbe) {
	srv := msgrpc.NewServer(log, internalToken)
	hs := health.NewServer()
	healthpb.RegisterHealthServer(srv, hs)
	probe := newHealthProbe(check, hs)
	probe.start(ctx)
	return srv, probe
}
