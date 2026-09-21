package handlers

import (
	"context"
	"errors"
	"hash/fnv"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

const busyMessage = "目前人數眾多，請稍後再試"

// isBusy reports whether err means the request gave up waiting (lock_timeout,
// statement_timeout or the client going away) rather than something being wrong.
func isBusy(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "55P03", // lock_not_available
			"57014": // query_canceled
			return true
		}
	}
	return false
}

// gateSet caps how many requests per key may work at once. Keys are hashed onto a
// fixed number of gates, so memory stays bounded however many keys clients send.
type gateSet struct {
	gates []chan struct{}
	wait  time.Duration
}

func newGateSet(stripes, perGate int, wait time.Duration) *gateSet {
	g := &gateSet{gates: make([]chan struct{}, stripes), wait: wait}
	for i := range g.gates {
		g.gates[i] = make(chan struct{}, perGate)
	}
	return g
}

// acquire waits up to g.wait for a free spot and returns its release func,
// or nil when the key stayed full or ctx ended.
func (g *gateSet) acquire(ctx context.Context, key string) func() {
	h := fnv.New32a()
	h.Write([]byte(key))
	gate := g.gates[h.Sum32()%uint32(len(g.gates))]

	timer := time.NewTimer(g.wait)
	defer timer.Stop()
	select {
	case gate <- struct{}{}:
		return func() { <-gate }
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return nil
	}
}
