package check

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"time"
)

type tcpCheck struct {
	host string // hostname or IP address of the service
	port int    // TCP port to connect to
}

func init() {
	RegisterWithFields("tcp_reachable", []string{"host", "port"}, func(cfg map[string]any) (Check, error) {
		host, err := strField(cfg, "host")
		if err != nil {
			return nil, fmt.Errorf("tcp_reachable: %w", err)
		}

		if host == "" {
			return nil, fmt.Errorf("tcp_reachable: missing %q", "host")
		}

		port, err := portField(cfg, "tcp_reachable")
		if err != nil {
			return nil, err
		}

		return &tcpCheck{
			host: host,
			port: port,
		}, nil
	})
}

func (t *tcpCheck) Run(ctx context.Context) Result {
	address := net.JoinHostPort(t.host, strconv.Itoa(t.port))

	dialer := net.Dialer{
		Timeout: 5 * time.Second,
	}

	conn, err := dialer.DialContext(ctx, "tcp", address)

	if err != nil {
		return Result{
			Name:    address,
			Status:  Fail,
			Message: fmt.Sprintf("service is unreachable: %v", err),
		}
	}

	defer conn.Close()

	return Result{
		Name:    address,
		Status:  Pass,
		Message: "service is reachable",
	}
}
