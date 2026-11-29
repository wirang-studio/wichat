package server

import (
	"context"
	"sync"
	"time"

	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
	msgrpc "github.com/wichat/wichat/backend/wi-shared/microservices/utils/grpc"
	chatv1 "github.com/wichat/wichat/backend/wi-shared/models/gen/chat/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

// probeInterval is how often dependency health is re-checked.
const probeInterval = 10 * time.Second

// probeTimeout bounds a single dependency health check.
const probeTimeout = 3 * time.Second

// healthProbe tracks whether dependencies are reachable and mirrors that
// state into the standard gRPC health service and the custom General.Health
// RPC. It starts NOT_SERVING until the first check passes.
//
// The check covers Postgres + ms-user (the hard dependencies for serving:
// messages cannot be read/written or authorized without them). Kafka and
// Elasticsearch are not in the probe — the wi-shared clients expose no
// ping, and both are proven at startup/runtime instead: ES auth by the
// search indexer's EnsureIndex call, Kafka SASL by the outbox relay's
// first publish and the indexer's first consume, with failures logged and
// retried. See server_run.go.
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
func (p *healthProbe) servingStatus() chatv1.ServingStatus {
	if p.isServing() {
		return chatv1.ServingStatus_SERVING_STATUS_SERVING
	}
	return chatv1.ServingStatus_SERVING_STATUS_NOT_SERVING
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
	srv := msgrpc.NewServer(log, internalToken, grpc.MaxRecvMsgSize(32<<20))
	hs := health.NewServer()
	healthpb.RegisterHealthServer(srv, hs)
	probe := newHealthProbe(check, hs)
	probe.start(ctx)
	return srv, probe
}
