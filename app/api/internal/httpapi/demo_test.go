package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/forhumanz/smoll/app/api/internal/contracts"
	"github.com/forhumanz/smoll/app/api/internal/decision"
	"github.com/forhumanz/smoll/app/api/internal/store"
	rand "math/rand/v2"
)

func newDemoRouter(demoMode bool) http.Handler {
	memory := store.NewMemory()
	svc := decision.NewService(nil, memory, rand.New(rand.NewPCG(1, 2)))
	return NewRouter(Deps{Decisions: svc, Store: memory, DemoMode: demoMode})
}

func postEmpty(router http.Handler, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestDemoRoutesDoNotExistOutsideDemoMode(t *testing.T) {
	router := newDemoRouter(false)

	for _, path := range []string{"/api/demo/reset", "/api/demo/seed"} {
		if rec := postEmpty(router, path); rec.Code != http.StatusNotFound {
			t.Fatalf("POST %s status = %d, want 404 outside demo mode", path, rec.Code)
		}
	}
}

func TestDemoSeedThenReset(t *testing.T) {
	router := newDemoRouter(true)

	rec := postEmpty(router, "/api/demo/seed")
	if rec.Code != http.StatusOK {
		t.Fatalf("seed status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var ack contracts.DemoAck
	if err := json.NewDecoder(rec.Body).Decode(&ack); err != nil || !ack.Seeded {
		t.Fatalf("seed ack = %+v, err = %v, want seeded", ack, err)
	}

	history := getJSON(router, "/api/history?user_id=demo-alex")
	if !strings.Contains(history.Body.String(), `"decision_id":"seed-decision-1"`) {
		t.Fatalf("history after seed = %s, want the seeded decisions", history.Body.String())
	}

	rec = postEmpty(router, "/api/demo/reset")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"reset":true`) {
		t.Fatalf("reset status = %d, body = %s", rec.Code, rec.Body.String())
	}
	history = getJSON(router, "/api/history?user_id=demo-alex")
	if !strings.Contains(history.Body.String(), `"decisions":[]`) {
		t.Fatalf("history after reset = %s, want empty", history.Body.String())
	}
}
