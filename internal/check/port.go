package check

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"syscall"
	"time"
)

type portCheck struct {
	host string // hostname or IP address to check
	port int    // TCP port to check
}

func init() {
	RegisterWithFields("port_free", []string{"host", "port"}, func(cfg map[string]any) (Check, error) {
		port, err := portField(cfg, "port_free")
		if err != nil {
			return nil, err
		}

		host, err := strField(cfg, "host")
		if err != nil {
			return nil, fmt.Errorf("port_free: %w", err)
		}

		if host == "" {
			host = "localhost"
		}

		return &portCheck{
			host: host,
			port: port,
		}, nil
	})
}

// isConnectionRefused reports whether err means nothing is listening, as
// opposed to DNS, timeout, or unreachable-network failures.
func isConnectionRefused(err error) bool {
	return errors.Is(err, syscall.ECONNREFUSED)
}

func (p *portCheck) Run(ctx context.Context) Result {
	address := net.JoinHostPort(p.host, strconv.Itoa(p.port))

	// Try to establish a TCP connection.
	dialer := net.Dialer{
		Timeout: 2 * time.Second,
	}

	conn, err := dialer.DialContext(ctx, "tcp", address)

	if err != nil {
		// Only a refusal proves nothing is listening. DNS failures,
		// timeouts, and unreachable hosts say nothing about the port.
		if isConnectionRefused(err) {
			return Result{
				Name:    address,
				Status:  Pass,
				Message: "port appears to be free",
			}
		}
		return Result{
			Name:    address,
			Status:  Warn,
			Message: fmt.Sprintf("could not determine whether port is free: %v", err),
		}
	}

	// A successful connection means something is listening.
	conn.Close()

	return Result{
		Name:    address,
		Status:  Fail,
		Message: "port is already in use",
	}
}
