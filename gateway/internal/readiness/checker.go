package readiness

import (
	"context"
	"fmt"
	"sort"

	"google.golang.org/grpc"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

type Checker struct {
	names   []string
	clients map[string]healthpb.HealthClient
}

func New(conns map[string]grpc.ClientConnInterface) *Checker {
	c := &Checker{clients: make(map[string]healthpb.HealthClient, len(conns))}
	for name, conn := range conns {
		c.names = append(c.names, name)
		c.clients[name] = healthpb.NewHealthClient(conn)
	}
	sort.Strings(c.names)
	return c
}

func (c *Checker) Ready(ctx context.Context) error {
	for _, name := range c.names {
		resp, err := c.clients[name].Check(ctx, &healthpb.HealthCheckRequest{})
		if err != nil {
			return fmt.Errorf("%s is unavailable: %w", name, err)
		}
		if resp.GetStatus() != healthpb.HealthCheckResponse_SERVING {
			return fmt.Errorf("%s is not serving", name)
		}
	}
	return nil
}
