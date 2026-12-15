package api

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

// ServeHTTP serves native TCP listeners and optionally enables live address
// changes. Switching listeners leaves established connections on the same
// HTTP server. initialHost is the host part of the original listen address;
// it decides which loopback/wildcard pair LAN toggling switches between so
// the address family is preserved.
func ServeHTTP(ctx context.Context, srv *http.Server, listener net.Listener, enabled, allowUpdates bool, initialHost string) error {
	return serveHTTP(ctx, srv, listener, enabled, allowUpdates, initialHost, net.Listen)
}

func serveHTTP(ctx context.Context, srv *http.Server, listener net.Listener, enabled, allowUpdates bool, initialHost string, listen func(string, string) (net.Listener, error)) error {
	// Long-lived requests (including proxied SSE in client mode) must stop before
	// Shutdown waits for them. Replacing a listener must keep this context alive.
	requestCtx, cancelRequests := context.WithCancel(ctx)
	defer cancelRequests()
	srv.BaseContext = func(net.Listener) context.Context { return requestCtx }

	var mu sync.Mutex
	stopped := false
	serveErrors := make(chan error, 1)
	reportError := func(err error) {
		select {
		case serveErrors <- err:
		default:
		}
	}
	start := func(current net.Listener) {
		go func() {
			err := srv.Serve(current)
			mu.Lock()
			defer mu.Unlock()
			// Closing a replaced listener is an expected part of switching addresses.
			if current == listener && !stopped {
				reportError(err)
			}
		}()
	}
	setLANAccessUpdater(nil)
	if allowUpdates {
		offHost, onHost := lanToggleHosts(initialHost)
		setLANAccessUpdater(func(nextEnabled bool, save func() error) error {
			mu.Lock()
			defer mu.Unlock()
			if stopped || ctx.Err() != nil {
				return http.ErrServerClosed
			}
			if nextEnabled == enabled {
				return save()
			}
			previousAddress := listener.Addr().String()
			_, port, err := net.SplitHostPort(previousAddress)
			if err != nil {
				return err
			}
			host := offHost
			if nextEnabled {
				host = onHost
			}
			_ = listener.Close()
			next, err := listen("tcp", net.JoinHostPort(host, port))
			if err == nil {
				err = save()
				if err == nil {
					listener = next
					enabled = nextEnabled
					start(next)
					return nil
				}
				_ = next.Close()
			}
			restored, restoreErr := listen("tcp", previousAddress)
			if restoreErr != nil {
				err = errors.Join(fmt.Errorf("apply LAN access: %w", err), fmt.Errorf("restore listener: %w", restoreErr))
				reportError(err)
				return err
			}
			listener = restored
			start(restored)
			return fmt.Errorf("apply LAN access: %w", err)
		})
	}
	start(listener)
	var serveErr error
	select {
	case <-ctx.Done():
	case serveErr = <-serveErrors:
	}
	// A listener failure must end active streams even if ctx is still live.
	cancelRequests()
	mu.Lock()
	stopped = true
	mu.Unlock()
	// Shutdown owns closing the active listener; closing it here first races
	// with net/http's listener cleanup and can turn a clean exit into net.ErrClosed.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		_ = srv.Close()
		return errors.Join(serveErr, err)
	}
	return serveErr
}

// lanToggleHosts picks the loopback and wildcard hosts used when toggling LAN
// access, preserving the address family of the original listen address. The
// family cannot be inferred from listener.Addr() alone: on some platforms an
// IPv4 wildcard bind reports an IPv6 wildcard address.
func lanToggleHosts(initialHost string) (offHost, onHost string) {
	if ip := net.ParseIP(initialHost); ip != nil && ip.To4() == nil {
		return "::1", "::"
	}
	return "127.0.0.1", "0.0.0.0"
}
