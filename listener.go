package go_framework_api

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	DefaultListenAddr  = ":4890"
	DefaultReadTimeout = 10 * time.Second
	DefaultIdleTimeout = 120 * time.Second
)

type Listener struct {
	Logger      *slog.Logger
	ListenAddr  string
	Context     context.Context
	ReadTimeout time.Duration
	IdleTimeout time.Duration
	MuxPatterns []MuxFunctions
	TLSCertPath string
	TLSKeyPath  string
	mux         http.Handler
}

type MuxFunctions struct {
	Pattern  string
	Function func(http.ResponseWriter, *http.Request)
}

type ListenerOptions func(*Listener)

// WithReadTimeout sets the read timeout for the Listener.
func WithReadTimeout(timeout time.Duration) ListenerOptions {
	return func(l *Listener) {
		l.ReadTimeout = timeout
	}
}

// WithIdleTimeout sets the idle timeout for the Listener.
func WithIdleTimeout(timeout time.Duration) ListenerOptions {
	return func(l *Listener) {
		l.IdleTimeout = timeout
	}
}

// WithListenAddr sets the listen address for the Listener.
func WithListenAddr(addr string) ListenerOptions {
	return func(l *Listener) {
		l.ListenAddr = addr
	}
}

// WithMuxFunctions sets the mux functions for the Listener.
func WithMuxFunctions(functions []MuxFunctions) ListenerOptions {
	return func(l *Listener) {
		l.MuxPatterns = functions
	}
}

// WithTLSConfig sets the TLS certificate and key paths for the Listener.
func WithTLSConfig(certPath, keyPath string) ListenerOptions {
	return func(l *Listener) {
		l.TLSCertPath = certPath
		l.TLSKeyPath = keyPath
	}
}

// NewListener creates a new Listener with the provided options.
//
// Defaults will be applied in case of missing options.
func NewListener(ctx context.Context, logger *slog.Logger, opts ...ListenerOptions) *Listener {
	listener := &Listener{
		ListenAddr:  DefaultListenAddr,
		ReadTimeout: DefaultReadTimeout,
		IdleTimeout: DefaultIdleTimeout,
		Context:     ctx,
	}

	for _, opt := range opts {
		opt(listener)
	}

	mux := http.NewServeMux()
	for _, pattern := range listener.MuxPatterns {
		mux.Handle(pattern.Pattern, logRequest(http.HandlerFunc(pattern.Function), *listener.Logger))
	}

	listener.mux = mux

	return listener
}

func logRequest(next http.Handler, logger slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Debug(fmt.Sprintf("requested %s from %s", r.URL.Path, r.RemoteAddr))
		next.ServeHTTP(w, r)
	})
}

// RunSecure starts the HTTP server with TLS encryption.
//
// Listener is started as new goroutine.
// It listens for incoming requests on the specified address and handles them using the configured mux patterns.
// The server will run until an interrupt signal is received, at which point it will attempt to gracefully shut down.
func (l *Listener) RunSecure() error {
	// Load tls keys
	cer, err := tls.LoadX509KeyPair(l.TLSCertPath, l.TLSKeyPath)
	if err != nil {
		return fmt.Errorf("failed to load tls certificate: %w", err)
	}

	server := &http.Server{
		Addr:        l.ListenAddr,
		Handler:     l.mux,
		ReadTimeout: l.ReadTimeout,
		IdleTimeout: l.IdleTimeout,
		TLSConfig:   &tls.Config{Certificates: []tls.Certificate{cer}},
	}

	// Start the server in a separate goroutine
	go func() {
		l.Logger.Info("Starting secure http server", "address", l.ListenAddr)

		// certificate is already loaded in TLSConfig
		if err := server.ListenAndServeTLS("", ""); !errors.Is(err, http.ErrServerClosed) {
			l.Logger.Error("error starting secure http server", "error", err.Error())
		}

		l.Logger.Info("stopping secure http server")
	}()

	// Wait for interrupt signal to gracefully stop the listener
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	// Wait one second for existing connections to close
	shutdownCtx, cancel := context.WithTimeout(l.Context, 1*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("failed to shutdown server: %w", err)
	}

	l.Logger.Info("stopped secure http server")

	return nil
}
