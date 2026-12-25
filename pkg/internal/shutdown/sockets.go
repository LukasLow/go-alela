// Package shutdown links upgraded connections to the server lifetime.
// net/http no longer tracks a connection once Hijack succeeds.
package shutdown

import (
	"context"
	"sync"
)

type key struct{}
type sockets struct {
	stopping <-chan struct{}
	active   sync.WaitGroup
}

// Track returns a server base context and a bounded wait function.
// Wait only after HTTP shutdown has drained all non-hijacked requests.
func Track(ctx context.Context) (context.Context, func(context.Context) error) {
	group := &sockets{stopping: ctx.Done()}
	return context.WithValue(ctx, key{}, group), func(limit context.Context) error {
		done := make(chan struct{})
		go func() { group.active.Wait(); close(done) }()
		select {
		case <-done:
			return nil
		case <-limit.Done():
			return limit.Err()
		}
	}
}

// Register before Hijack to avoid racing Wait. A caller mounting its own
// server retains ownership and receives no shutdown notification.
func Register(ctx context.Context) (<-chan struct{}, func()) {
	group, _ := ctx.Value(key{}).(*sockets)
	if group == nil {
		return nil, func() {}
	}
	group.active.Add(1)
	return group.stopping, group.active.Done
}

// Stopping closes when the managed server starts draining. A custom mount
// without a managed lifetime gets a nil channel.
func Stopping(ctx context.Context) <-chan struct{} {
	group, _ := ctx.Value(key{}).(*sockets)
	if group == nil {
		return nil
	}
	return group.stopping
}
