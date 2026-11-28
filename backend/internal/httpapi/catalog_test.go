package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/forhumanz/smoll/backend/internal/catalog"
	"github.com/forhumanz/smoll/backend/internal/contracts"
	"github.com/forhumanz/smoll/backend/internal/persona"
)

func TestActionsReturnsTheStaticCatalogue(t *testing.T) {
	rec := getJSON(newDecisionRouter(), "/api/actions")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var got contracts.ActionsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
	if len(got.Actions) != len(catalog.All()) || len(got.Actions) < 20 {
		t.Fatalf("actions = %d, want the whole catalogue (%d)", len(got.Actions), len(catalog.All()))
	}
	if got.Actions[0].ID != catalog.All()[0].ID || got.Actions[0].Title == "" {
		t.Fatalf("first action = %+v, want the catalogue entry", got.Actions[0])
	}
}

func TestDemoConfigListsTheThreeContextsAndPersonas(t *testing.T) {
	// The route exists outside demo mode: it only describes the selectable options.
	rec := getJSON(newDemoRouter(false), "/api/demo/config")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var got contracts.DemoConfig
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
	var contexts, personas []string
	for _, c := range got.Contexts {
		contexts = append(contexts, c.ID)
	}
	for _, p := range got.Personas {
		personas = append(personas, p.ID)
	}
	if !slices.Equal(contexts, []string{"office", "home", "family"}) {
		t.Errorf("contexts = %v, want [office home family]", contexts)
	}
	var want []string
	for _, p := range persona.All() {
		want = append(want, p.ID)
	}
	if !slices.Equal(personas, want) || len(personas) != 3 {
		t.Errorf("personas = %v, want %v", personas, want)
	}
}

func corsRequest(router http.Handler, method, path, origin string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Origin", origin)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestCORSAllowsOnlyConfiguredOrigins(t *testing.T) {
	router := NewRouter(Deps{AllowedOrigins: []string{"http://localhost:3000"}})

	allowed := corsRequest(router, http.MethodGet, "/health", "http://localhost:3000")
	if got := allowed.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Errorf("allowed origin header = %q, want the request origin", got)
	}
	other := corsRequest(router, http.MethodGet, "/health", "https://evil.example")
	if got := other.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("unlisted origin got Access-Control-Allow-Origin = %q, want none", got)
	}
}

func TestCORSAnswersPreflightWithoutReachingTheRoutes(t *testing.T) {
	router := NewRouter(Deps{AllowedOrigins: []string{"http://localhost:3000"}})

	rec := corsRequest(router, http.MethodOptions, "/api/decision", "http://localhost:3000")

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Headers") != "Content-Type" || rec.Header().Get("Access-Control-Allow-Methods") == "" {
		t.Errorf("preflight headers = %v, want allowed methods and Content-Type", rec.Header())
	}
}
