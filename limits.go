package main

import (
	"log"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strings"
	"sync"
	"time"
)

// ---------------- CLIENT ADDRESS ----------------

// trustedProxies are the hops allowed to report the client address: private
// networks (a local reverse proxy) and Cloudflare (cloudflare.com/ips).
var trustedProxies = parsePrefixes(
	"127.0.0.0/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "::1/128", "fc00::/7",

	"173.245.48.0/20", "103.21.244.0/22", "103.22.200.0/22", "103.31.4.0/22",
	"141.101.64.0/18", "108.162.192.0/18", "190.93.240.0/20", "188.114.96.0/20",
	"197.234.240.0/22", "198.41.128.0/17", "162.158.0.0/15", "104.16.0.0/13",
	"104.24.0.0/14", "172.64.0.0/13", "131.0.72.0/22",
	"2400:cb00::/32", "2606:4700::/32", "2803:f800::/32", "2405:b500::/32",
	"2405:8100::/32", "2a06:98c0::/29", "2c0f:f248::/32",
)

func parsePrefixes(list ...string) []netip.Prefix {
	out := make([]netip.Prefix, len(list))
	for i, s := range list {
		out[i] = netip.MustParsePrefix(s)
	}
	return out
}

func isTrustedProxy(ip netip.Addr) bool {
	for _, p := range trustedProxies {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

// clientIP walks X-Forwarded-For from the nearest hop outwards and stops at
// the first address that is not a trusted proxy. Anything further left was
// written by the client and cannot be believed.
func clientIP(r *http.Request) netip.Addr {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}
	}
	ip = ip.Unmap()

	hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for i := len(hops) - 1; i >= 0 && isTrustedProxy(ip); i-- {
		next, err := netip.ParseAddr(strings.TrimSpace(hops[i]))
		if err != nil {
			break
		}
		ip = next.Unmap()
	}
	return ip
}

// ---------------- RATE LIMIT ----------------

// rateLimiter allows perMinute events per client, with bursts of that size.
type rateLimiter struct {
	perMinute float64

	mu        sync.Mutex
	clients   map[netip.Addr]bucket
	lastPurge time.Time
}

type bucket struct {
	tokens float64
	seen   time.Time
}

func newRateLimiter(perMinute int) *rateLimiter {
	return &rateLimiter{perMinute: float64(perMinute), clients: map[netip.Addr]bucket{}}
}

// allow reports whether the client may go ahead and, if not, how long to wait.
func (l *rateLimiter) allow(ip netip.Addr, now time.Time) (bool, time.Duration) {
	if l.perMinute <= 0 {
		return true, 0
	}
	// One IPv6 customer usually holds a whole /64.
	if ip.Is6() {
		if p, err := ip.WithZone("").Prefix(64); err == nil {
			ip = p.Addr()
		}
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	// After a minute idle a bucket is full again, the same as not existing.
	if now.Sub(l.lastPurge) > time.Minute {
		for k, b := range l.clients {
			if now.Sub(b.seen) > time.Minute {
				delete(l.clients, k)
			}
		}
		l.lastPurge = now
	}

	b, ok := l.clients[ip]
	if !ok {
		b = bucket{tokens: l.perMinute, seen: now}
	}
	b.tokens = min(l.perMinute, b.tokens+now.Sub(b.seen).Minutes()*l.perMinute)
	b.seen = now
	allowed := b.tokens >= 1
	if allowed {
		b.tokens--
	}
	l.clients[ip] = b
	if allowed {
		return true, 0
	}
	return false, time.Duration((1 - b.tokens) / l.perMinute * float64(time.Minute))
}

// ---------------- STORAGE LIMIT ----------------

const (
	diskBlock     = 4096
	pasteOverhead = 2 * diskBlock // the .lang and .meta files

	rescanInterval = 5 * time.Second
)

// storageQuota caps the disk space used by all pastes together.
type storageQuota struct {
	max int64

	mu       sync.Mutex
	used     int64
	lastScan time.Time
}

func onDisk(size int64) int64 {
	return (size + diskBlock - 1) / diskBlock * diskBlock
}

// rescan measures the data directory, which also accounts for deletions.
func (q *storageQuota) rescan() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.scanLocked()
}

func (q *storageQuota) scanLocked() {
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		log.Printf("measure storage: %v", err)
		return
	}
	var total int64
	for _, e := range entries {
		// Uploads in progress are counted when they are reserved.
		if strings.HasPrefix(e.Name(), uploadPrefix) {
			continue
		}
		if info, err := e.Info(); err == nil {
			total += onDisk(info.Size())
		}
	}
	q.used = total
	q.lastScan = time.Now()
}

// reserve claims space for a paste of the given size, if there is room.
func (q *storageQuota) reserve(size int64) bool {
	if q.max <= 0 {
		return true
	}
	need := onDisk(size) + pasteOverhead
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.used+need > q.max && time.Since(q.lastScan) > rescanInterval {
		q.scanLocked()
	}
	if q.used+need > q.max {
		return false
	}
	q.used += need
	return true
}
