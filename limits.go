package main

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// limit stops password guessing. Kept in memory: it starts again when the app does, and each copy of the app counts its own.
type limit struct {
	mu     sync.Mutex
	tries  int
	period time.Duration
	seen   map[string]*window
}

type window struct {
	count int
	ends  time.Time
}

func newLimit(tries int, period time.Duration) *limit {
	return &limit{tries: tries, period: period, seen: map[string]*window{}}
}

// allow counts one try, and says whether it may go on.
func (l *limit) allow(who string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if len(l.seen) > 10_000 {
		for key, w := range l.seen {
			if now.After(w.ends) {
				delete(l.seen, key)
			}
		}
	}
	w := l.seen[who]
	if w == nil || now.After(w.ends) {
		w = &window{ends: now.Add(l.period)}
		l.seen[who] = w
	}
	w.count++
	return w.count <= l.tries
}

func (l *limit) forget(who string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.seen, who)
}

// address is who is asking. On a symplax.app address two proxies stand in front of the app, Cloudflare and then
// Symplax, so it is the last but one.
func address(r *http.Request) string {
	passed := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	if n := len(passed); n > 1 {
		return strings.TrimSpace(passed[n-2])
	}
	if one := strings.TrimSpace(passed[0]); one != "" {
		return one
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	return host
}
