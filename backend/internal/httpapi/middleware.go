package httpapi

import (
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// maxBodyBytes matches the contract: bodies are at most 4 KB.
const maxBodyBytes = 4 << 10

// publicRoutes are the operations with `security: []` in api/openapi.yaml.
// TestPublicRoutesMatchTheContract keeps the two in step.
var publicRoutes = map[string]bool{
	"GET /healthz":  true,
	"POST /v1/pair": true,
}

const (
	msgUnauthorized    = "Este tablet ainda não está ligado ao TPC+. Pede a um adulto para o emparelhar."
	msgTooManyRequests = "Calma! Espera um bocadinho e tenta outra vez."
	msgBadCode         = "Este código não funciona. Pode estar errado ou já ter expirado: pede um novo."
)

// Limits are the request budgets. Each is a token bucket: Burst requests at
// once, refilled at Rate per second.
type Limits struct {
	DeviceRate  float64 // requests per second per device
	DeviceBurst int

	// Pairing attempts for the whole server, paired or not: with one family,
	// a global budget stops guessing codes from any number of addresses.
	PairRate  float64
	PairBurst int
}

// DefaultLimits are generous for a child tapping and strict for guessing:
// 10 pairing attempts per 15 minutes against ~10^9 codes.
var DefaultLimits = Limits{
	DeviceRate:  5,
	DeviceBurst: 30,
	PairRate:    10.0 / (15 * 60),
	PairBurst:   10,
}

// guard limits bodies, authenticates devices and applies the per-device
// rate limit before a request reaches the API.
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		if strings.HasSuffix(r.URL.Path, "/questions") || strings.HasPrefix(r.URL.Path, "/v1/voice/") {
			// A reply, or its reading, takes longer than the usual limit. Not
			// every ResponseWriter can change it, and then the limit stays.
			_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(askTimeout + 5*time.Second))
		}

		method := r.Method
		if method == http.MethodHead {
			method = http.MethodGet // the mux answers HEAD with the GET handler
		}
		if publicRoutes[method+" "+r.URL.Path] {
			next.ServeHTTP(w, r)
			return
		}

		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			writeError(w, http.StatusUnauthorized, ErrorErrorCodeUnauthorized, msgUnauthorized)
			return
		}
		d, err := s.devices.Authenticate(token)
		if err != nil {
			writeError(w, http.StatusUnauthorized, ErrorErrorCodeUnauthorized, msgUnauthorized)
			return
		}

		if ok, wait := s.deviceLimit.allow(d.ID); !ok {
			tooManyRequests(w, wait)
			return
		}
		next.ServeHTTP(w, r.WithContext(WithDevice(r.Context(), d.ID)))
	})
}

func tooManyRequests(w http.ResponseWriter, wait time.Duration) {
	w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
	writeError(w, http.StatusTooManyRequests, ErrorErrorCodeTooManyRequests, msgTooManyRequests)
}

// limiter is a set of token buckets, one per key.
type limiter struct {
	rate  float64
	burst float64
	now   func() time.Time

	mu      sync.Mutex
	buckets map[string]*bucket
}

type bucket struct {
	tokens float64
	last   time.Time
}

func newLimiter(rate float64, burst int, now func() time.Time) *limiter {
	return &limiter{rate: rate, burst: float64(burst), now: now, buckets: map[string]*bucket{}}
}

// allow takes one token for key. When none is left it reports how long
// until one is.
func (l *limiter) allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	b.tokens = math.Min(l.burst, b.tokens+now.Sub(b.last).Seconds()*l.rate)
	b.last = now

	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	return false, time.Duration((1 - b.tokens) / l.rate * float64(time.Second))
}
