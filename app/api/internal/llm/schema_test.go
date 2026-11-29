package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"
)

func TestCompleteSendsOutputSchemaWhenGiven(t *testing.T) {
	schema := json.RawMessage(`{"type":"object","additionalProperties":false}`)
	var body map[string]any

	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, fakeMessage("end_turn", textContent))
	})

	if _, err := newTestClient(t, srv.URL, 5*time.Second).Complete(context.Background(), "s", "u", schema); err != nil {
		t.Fatalf("Complete() unexpected error: %v", err)
	}

	outputConfig, ok := body["output_config"].(map[string]any)
	if !ok {
		t.Fatalf("request has no output_config: %v", body)
	}
	format, ok := outputConfig["format"].(map[string]any)
	if !ok {
		t.Fatalf("output_config has no format: %v", outputConfig)
	}
	if format["type"] != "json_schema" {
		t.Errorf("format.type = %v, want json_schema", format["type"])
	}
	if schemaObj, ok := format["schema"].(map[string]any); !ok || schemaObj["additionalProperties"] != false {
		t.Errorf("format.schema = %v, want the schema given to Complete", format["schema"])
	}
}

func TestCompleteOmitsOutputConfigWithoutSchema(t *testing.T) {
	var body map[string]any

	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, fakeMessage("end_turn", textContent))
	})

	if _, err := newTestClient(t, srv.URL, 5*time.Second).Complete(context.Background(), "s", "u", nil); err != nil {
		t.Fatalf("Complete() unexpected error: %v", err)
	}
	if _, ok := body["output_config"]; ok {
		t.Fatalf("request carries output_config without a schema: %v", body["output_config"])
	}
}
