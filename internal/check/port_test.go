package check

import (
	"context"
	"errors"
	"fmt"
	"net"
	"syscall"
	"testing"
)

func TestPortCheck(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	port := listener.Addr().(*net.TCPAddr).Port

	c := &portCheck{
		host: "127.0.0.1",
		port: port,
	}

	got := c.Run(context.Background())

	if got.Status != Fail {
		t.Errorf("expected occupied port to Fail, got %v", got.Status)
	}
}

func TestPortCheckFree(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()

	c := &portCheck{host: "127.0.0.1", port: port}
	got := c.Run(context.Background())

	if got.Status != Pass {
		t.Errorf("expected free port to Pass, got %v: %s", got.Status, got.Message)
	}
}

func TestIsConnectionRefused(t *testing.T) {
	if !isConnectionRefused(fmt.Errorf("dial tcp: %w", syscall.ECONNREFUSED)) {
		t.Error("wrapped ECONNREFUSED not recognised")
	}
	if isConnectionRefused(errors.New("dial tcp: no such host")) {
		t.Error("unrelated error recognised as refused")
	}
}

func TestPortCheckFactoryInvalidPort(t *testing.T) {
	_, err := Build("port_free", map[string]any{
		"port": 70000,
	})

	if err == nil {
		t.Error("expected invalid port error")
	}
}

func TestPortCheckFactoryMissingPort(t *testing.T) {
	_, err := Build("port_free", map[string]any{})

	if err == nil {
		t.Error("expected missing port error")
	}
}
