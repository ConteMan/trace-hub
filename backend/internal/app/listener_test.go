package app

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestListenWithPortFallbackUsesNextPort(t *testing.T) {
	t.Setenv("TRACE_HUB_PORT_FALLBACK_ATTEMPTS", "3")

	blocked, _, err := listenWithPortFallback("127.0.0.1", 0)
	if err != nil {
		t.Fatalf("listen blocked port: %v", err)
	}
	defer blocked.Close()

	blockedPort := blocked.Addr().(*net.TCPAddr).Port
	listener, port, err := listenWithPortFallback("127.0.0.1", blockedPort)
	if err != nil {
		t.Fatalf("listen with fallback: %v", err)
	}
	defer listener.Close()

	if port != blockedPort+1 {
		t.Fatalf("expected fallback port %d, got %d", blockedPort+1, port)
	}
}

func TestWriteBaseURLFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "runtime", "base-url.txt")

	if err := writeBaseURLFile(path, "127.0.0.1", 18424); err != nil {
		t.Fatalf("write base url file: %v", err)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read base url file: %v", err)
	}

	if got := strings.TrimSpace(string(content)); got != "http://127.0.0.1:18424" {
		t.Fatalf("unexpected base url content %q", got)
	}
}

func TestListenWithPortFallbackReturnsBoundEphemeralPort(t *testing.T) {
	listener, port, err := listenWithPortFallback("127.0.0.1", 0)
	if err != nil {
		t.Fatalf("listen with ephemeral port: %v", err)
	}
	defer listener.Close()

	if port == 0 {
		t.Fatal("expected non-zero bound port")
	}

	if got := listener.Addr().(*net.TCPAddr).Port; got != port {
		t.Fatalf("expected reported port %d to match listener port %d", port, got)
	}
}
