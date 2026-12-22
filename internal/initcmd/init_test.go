package initcmd

import (
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Inengs/vitals/internal/config"
)

func TestDetectAndRenderRoundTrip(t *testing.T) {
	fsys := fstest.MapFS{
		"go.mod":             {Data: []byte("module example\ngo 1.22.3\n")},
		".env.example":       {Data: []byte("TOKEN=secret-value\nPORT=5432\n")},
		"docker-compose.yml": {Data: []byte("services:\n  db:\n    ports:\n      - \"5432:5432\"\n")},
	}
	entries, err := Detect(fsys)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Render(entries)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "secret-value") || strings.Contains(string(b), "command") {
		t.Fatalf("unsafe output: %s", b)
	}
	cfg, err := config.ParseBytes(b)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.BuildChecks(); err != nil {
		t.Fatal(err)
	}
}

func TestDetectComposePortsAndDockerDedup(t *testing.T) {
	fsys := fstest.MapFS{
		"Dockerfile": {Data: []byte("FROM scratch\n")},
		"docker-compose.yml": {Data: []byte(`
services:
  db:
    ports:
      - "127.0.0.1:5433:5432"
      - "5432:5432"
  web:
    ports:
      - "8080:80"
      - "8080:80"
`)},
	}
	entries, err := Detect(fsys)
	if err != nil {
		t.Fatal(err)
	}

	counts := map[string]int{}
	for _, e := range entries {
		key := e["type"].(string)
		if p, ok := e["port"].(int); ok {
			key += "/" + strconv.Itoa(p)
		}
		counts[key]++
	}

	if counts["docker_running"] != 1 {
		t.Errorf("docker_running count = %d, want 1 (entries: %v)", counts["docker_running"], entries)
	}
	for _, want := range []string{"port_free/5433", "port_free/5432", "port_free/8080"} {
		if counts[want] != 1 {
			t.Errorf("%s count = %d, want 1 (entries: %v)", want, counts[want], entries)
		}
	}
}
