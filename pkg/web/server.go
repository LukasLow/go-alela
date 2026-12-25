// Package web starts an Alela server from a site's main.go.
package web

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/LukasLow/go-alela/pkg/internal/shutdown"
	"github.com/LukasLow/go-alela/pkg/security"
)

// Options configures one server. Address can be overridden with ALELA_ADDR or -addr.
type Options struct {
	Security   security.Options
	Name       string
	Address    string
	Middleware func(http.Handler) http.Handler
}

// Handler is supplied by the compiler during initialization of the generated project.
var Handler func() http.Handler

type defaultSecurityHandler struct {
	http.Handler
	router http.Handler
}

// WithDefaultSecurity protects a generated router for direct embedding.
// Run applies the server's security options when it serves this handler.
func WithDefaultSecurity(router http.Handler) http.Handler {
	return defaultSecurityHandler{Handler: security.Wrap(router, security.Options{}), router: router}
}

// Run starts a listener and drains active requests on interrupt.
func Run(opts Options) error {
	if Handler == nil {
		return sourceRun()
	}
	addr := opts.Address
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	if env := os.Getenv("ALELA_ADDR"); env != "" {
		addr = env
	}
	flags := flag.NewFlagSet(opts.Name, flag.ContinueOnError)
	flags.StringVar(&addr, "addr", addr, "HTTP listen address")
	if err := flags.Parse(os.Args[1:]); err != nil {
		return err
	}
	h := Handler()
	if generated, ok := h.(defaultSecurityHandler); ok {
		h = generated.router
	}
	if opts.Middleware != nil {
		h = opts.Middleware(h)
	}
	h = security.Wrap(h, opts.Security)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	log.Printf("%s · http://%s", opts.Name, listener.Addr())
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// The Windows CLI closes this dedicated pipe to request a graceful restart.
	if os.Getenv("ALELA_MANAGED_STDIN") == "1" {
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		go func() { var b [1]byte; _, _ = os.Stdin.Read(b[:]); cancel() }()
		return serve(ctx, listener, h)
	}
	return serve(ctx, listener, h)
}

func serve(ctx context.Context, listener net.Listener, h http.Handler) error {
	tracked, waitSockets := shutdown.Track(ctx)
	// Give ordinary requests the shutdown window. Long-lived streams
	// observe the server signal separately through the tracked context.
	requests, cancelRequests := context.WithCancel(context.WithoutCancel(tracked))
	defer cancelRequests()
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, IdleTimeout: 90 * time.Second, BaseContext: func(net.Listener) context.Context { return requests }}
	exit := make(chan error, 1)
	go func() { exit <- srv.Serve(listener) }()
	select {
	case err := <-exit:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		drain, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(drain); err != nil {
			_ = srv.Close()
			return fmt.Errorf("shutdown: %w", err)
		}
		return waitSockets(drain)
	}
}
