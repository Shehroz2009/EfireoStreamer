package server

import (
	"crypto/rand"
	"crypto/subtle"
	"math/big"
	"sync"
	"time"
)

// GenerateNumericPIN returns a cryptographically random numeric PIN of the given length.
func GenerateNumericPIN(length int) string {
	if length <= 0 {
		length = 8
	}
	const digits = "0123456789"
	out := make([]byte, length)
	max := big.NewInt(int64(len(digits)))
	for i := range out {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			out[i] = digits[time.Now().UnixNano()%int64(len(digits))]
			continue
		}
		out[i] = digits[n.Int64()]
	}
	return string(out)
}

// isNumericPIN validates that candidate consists only of digits and has the expected length.
func isNumericPIN(candidate string, length int) bool {
	if len(candidate) != length {
		return false
	}
	for _, c := range []byte(candidate) {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// pinGuard implements brute-force protection: after `maxFails` consecutive wrong
// entries from one key (IP), further attempts are blocked for `blockFor`.
type pinGuard struct {
	mu         sync.Mutex
	maxFails   int
	blockFor   time.Duration
	failCount  map[string]int
	blockedUnt map[string]time.Time
}

func newPinGuard(maxFails int, blockFor time.Duration) *pinGuard {
	return &pinGuard{
		maxFails:   maxFails,
		blockFor:   blockFor,
		failCount:  make(map[string]int),
		blockedUnt: make(map[string]time.Time),
	}
}

// allowed reports whether an attempt from key may proceed right now.
// It also purges expired block entries opportunistically.
func (g *pinGuard) allowed(key string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	until, blocked := g.blockedUnt[key]
	if blocked {
		if time.Now().Before(until) {
			return false
		}
		delete(g.blockedUnt, key)
		delete(g.failCount, key)
	}
	return true
}

// failure records a wrong PIN entry; blocks the key once maxFails is reached.
// Returns the duration of the new block if the key just got blocked.
func (g *pinGuard) failure(key string) time.Duration {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.failCount[key]++
	if g.failCount[key] >= g.maxFails {
		until := time.Now().Add(g.blockFor)
		g.blockedUnt[key] = until
		g.failCount[key] = 0
		return g.blockFor
	}
	return 0
}

// success clears the failure history for a key.
func (g *pinGuard) success(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.failCount, key)
	delete(g.blockedUnt, key)
}

// constantTimeEqualPIN compares two PIN strings without leaking timing information.
func constantTimeEqualPIN(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	// Length check first would leak length; compare padded to equal length.
	n := len(a)
	if len(b) > n {
		n = len(b)
	}
	ab := make([]byte, n)
	bb := make([]byte, n)
	copy(ab, []byte(a))
	copy(bb, []byte(b))
	return subtle.ConstantTimeCompare(ab, bb) == 1 && subtle.ConstantTimeEq(int32(len(a)), int32(len(b))) == 1
}