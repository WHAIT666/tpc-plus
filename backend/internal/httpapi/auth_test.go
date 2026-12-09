package httpapi

import (
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
)

type operation struct {
	method, path string
	public       bool
}

// contractOperations reads every operation from api/openapi.yaml and
// whether it overrides security with `security: []`.
func contractOperations(t *testing.T) []operation {
	t.Helper()
	b, err := os.ReadFile("../../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths map[string]map[string]struct {
			Security *[]map[string][]string `yaml:"security"`
		} `yaml:"paths"`
	}
	if err := yaml.Unmarshal(b, &spec); err != nil {
		t.Fatal(err)
	}

	var ops []operation
	for path, methods := range spec.Paths {
		for method, op := range methods {
			public := op.Security != nil && len(*op.Security) == 0
			ops = append(ops, operation{method: strings.ToUpper(method), path: path, public: public})
		}
	}
	if len(ops) == 0 {
		t.Fatal("no operations in the contract")
	}
	return ops
}

// The guard's public routes are exactly the contract's `security: []`
// operations: a new endpoint is protected unless the contract says not.
func TestPublicRoutesMatchTheContract(t *testing.T) {
	var fromContract []string
	for _, op := range contractOperations(t) {
		if op.public {
			fromContract = append(fromContract, op.method+" "+op.path)
		}
	}
	var inGuard []string
	for r := range publicRoutes {
		inGuard = append(inGuard, r)
	}
	slices.Sort(fromContract)
	slices.Sort(inGuard)
	if !slices.Equal(fromContract, inGuard) {
		t.Errorf("public routes: contract %v, guard %v", fromContract, inGuard)
	}
}

// Every protected operation refuses a request without a valid token, before
// it reads the body.
func TestProtectedRoutesNeedAToken(t *testing.T) {
	f := newFixture(t)
	for _, op := range contractOperations(t) {
		if op.public {
			continue
		}
		path := strings.ReplaceAll(op.path, "{session_id}", "s_0000000000000001")
		for _, token := range []string{"", "not-a-token", strings.Repeat("a", 43)} {
			status, raw := f.doAs(token, op.method, path, []byte(`{}`))
			assertError(t, status, raw, http.StatusUnauthorized, ErrorErrorCodeUnauthorized)
		}
	}
}

func TestPairingGivesAWorkingTokenOnce(t *testing.T) {
	f := newFixture(t)
	code, _, err := f.devices.NewCode("phone")
	if err != nil {
		t.Fatal(err)
	}

	status, raw := f.doAs("", http.MethodPost, "/v1/pair", PairRequest{Code: code})
	if status != http.StatusOK {
		t.Fatalf("pair: %d %s", status, raw)
	}
	var paired PairResponse
	decode(t, raw, &paired)

	status, raw = f.doAs(paired.DeviceToken, http.MethodGet, "/v1/skills", nil)
	if status != http.StatusOK {
		t.Errorf("new token rejected: %d %s", status, raw)
	}

	status, raw = f.doAs("", http.MethodPost, "/v1/pair", PairRequest{Code: code})
	assertError(t, status, raw, http.StatusUnauthorized, ErrorErrorCodeUnauthorized)
}

func TestWrongPairingCodes(t *testing.T) {
	f := newFixture(t)
	for _, code := range []string{"AAAAAA", "", "k7mx3q", strings.Repeat("A", 100)} {
		status, raw := f.doAs("", http.MethodPost, "/v1/pair", PairRequest{Code: code})
		assertError(t, status, raw, http.StatusUnauthorized, ErrorErrorCodeUnauthorized)
	}
	status, raw := f.doAs("", http.MethodPost, "/v1/pair", []byte(`{"code":`))
	assertError(t, status, raw, http.StatusBadRequest, ErrorErrorCodeBadRequest)
}

// Pairing attempts share one budget for the whole server, so a code
// cannot be guessed by spreading attempts over addresses.
func TestPairingIsRateLimited(t *testing.T) {
	f := newFixture(t, WithLimits(Limits{DeviceRate: 100, DeviceBurst: 100, PairRate: 0.001, PairBurst: 3}))
	for i := range 3 {
		status, _ := f.doAs("", http.MethodPost, "/v1/pair", PairRequest{Code: "AAAAAA"})
		if status != http.StatusUnauthorized {
			t.Fatalf("attempt %d: %d, want 401", i+1, status)
		}
	}

	// Even the right code waits once the budget is spent.
	code, _, err := f.devices.NewCode("phone")
	if err != nil {
		t.Fatal(err)
	}
	status, raw := f.doAs("", http.MethodPost, "/v1/pair", PairRequest{Code: code})
	assertError(t, status, raw, http.StatusTooManyRequests, ErrorErrorCodeTooManyRequests)
}

func TestDeviceRateLimit(t *testing.T) {
	f := newFixture(t, WithLimits(Limits{DeviceRate: 0.01, DeviceBurst: 5, PairRate: 1, PairBurst: 1}))
	for i := range 5 {
		if status, raw := f.do(http.MethodGet, "/v1/skills", nil); status != http.StatusOK {
			t.Fatalf("request %d: %d %s", i+1, status, raw)
		}
	}

	req, _ := http.NewRequest(http.MethodGet, f.http.URL+"/v1/skills", nil)
	req.Header.Set("Authorization", "Bearer "+f.token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusTooManyRequests || resp.Header.Get("Retry-After") == "" {
		t.Errorf("6th request: %d, Retry-After %q; want 429 with Retry-After", resp.StatusCode, resp.Header.Get("Retry-After"))
	}

	// /healthz is not limited, so Caddy and the deploy job always see it,
	// with GET or HEAD.
	for _, m := range []string{http.MethodGet, http.MethodHead} {
		if status, _ := f.doAs("", m, "/healthz", nil); status != http.StatusOK {
			t.Errorf("%s /healthz while limited: %d", m, status)
		}
	}
}

func TestBodiesOver4KBAreRejected(t *testing.T) {
	f := newFixture(t)
	big := `{"skill_id":"mat.fracoes_equivalentes","level":1,"pad":"` + strings.Repeat("x", maxBodyBytes) + `"}`
	status, raw := f.do(http.MethodPost, "/v1/sessions", []byte(big))
	assertError(t, status, raw, http.StatusBadRequest, ErrorErrorCodeBadRequest)
}

func TestRevokedDeviceIsRejected(t *testing.T) {
	f := newFixture(t)
	if err := f.devices.Revoke(f.deviceID); err != nil {
		t.Fatal(err)
	}
	status, raw := f.do(http.MethodGet, "/v1/skills", nil)
	assertError(t, status, raw, http.StatusUnauthorized, ErrorErrorCodeUnauthorized)
}

// The attempt log knows which device did each session: the evidence that
// she practised on her own tablet.
func TestSessionsRecordTheDevice(t *testing.T) {
	f := newFixture(t)
	s := f.startSession(exact.SkillEquivalentFractions, 1)
	got, ok := f.log.Session(s.SessionId)
	if !ok || got.Device != f.deviceID {
		t.Errorf("session device = %q, want %q", got.Device, f.deviceID)
	}
}

func TestLimiterRefills(t *testing.T) {
	now := time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC)
	l := newLimiter(1, 2, func() time.Time { return now })

	for i := range 2 {
		if ok, _ := l.allow("d"); !ok {
			t.Fatalf("request %d refused within the burst", i+1)
		}
	}
	ok, wait := l.allow("d")
	if ok || wait <= 0 || wait > time.Second {
		t.Errorf("third request: ok %v, wait %v; want refused with a wait up to 1s", ok, wait)
	}
	if ok, _ := l.allow("other"); !ok {
		t.Error("another key shares the bucket")
	}

	now = now.Add(time.Second)
	if ok, _ := l.allow("d"); !ok {
		t.Error("bucket did not refill after 1s")
	}
}
