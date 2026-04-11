package app

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

const defaultPortFallbackAttempts = 10

func listenWithPortFallback(host string, preferredPort int) (net.Listener, int, error) {
	maxAttempts := portFallbackAttempts()
	var lastErr error

	for offset := 0; offset <= maxAttempts; offset++ {
		port := preferredPort + offset
		listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", host, port))
		if err == nil {
			addr, ok := listener.Addr().(*net.TCPAddr)
			if !ok {
				listener.Close()
				return nil, 0, fmt.Errorf("unexpected listener addr type %T", listener.Addr())
			}
			return listener, addr.Port, nil
		}
		if !errors.Is(err, syscall.EADDRINUSE) {
			return nil, 0, err
		}
		lastErr = err
	}

	return nil, 0, fmt.Errorf("listen with fallback from %s:%d after %d attempts: %w", host, preferredPort, maxAttempts, lastErr)
}

func portFallbackAttempts() int {
	value := strings.TrimSpace(os.Getenv("TRACE_HUB_PORT_FALLBACK_ATTEMPTS"))
	if value == "" {
		return defaultPortFallbackAttempts
	}

	attempts, err := strconv.Atoi(value)
	if err != nil || attempts < 0 {
		return defaultPortFallbackAttempts
	}
	return attempts
}

func writeBaseURLFile(path string, host string, port int) error {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(fmt.Sprintf("http://%s:%d", host, port)), 0o640)
}
