package server

import (
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/time/rate"
)

// client is what one address has done lately.
type client struct {
	create, miss, join *rate.Limiter
	screens            atomic.Int32
	seen               time.Time
}

type limiter struct {
	mu   sync.Mutex
	seen map[string]*client
}

func (l *limiter) get(address string) *client {
	l.mu.Lock()
	defer l.mu.Unlock()
	c := l.seen[address]
	if c == nil {
		c = &client{
			create: rate.NewLimiter(rate.Every(time.Minute), 10),
			miss:   rate.NewLimiter(rate.Every(6*time.Second), 10),
			join:   rate.NewLimiter(rate.Every(10*time.Second), 20),
		}
		l.seen[address] = c
	}
	c.seen = time.Now()
	return c
}

// sweep forgets addresses whose limits have long been restored.
func (l *limiter) sweep() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for a, c := range l.seen {
		if time.Since(c.seen) > 30*time.Minute && c.screens.Load() == 0 {
			delete(l.seen, a)
		}
	}
}
