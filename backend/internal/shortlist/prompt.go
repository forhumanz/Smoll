package shortlist

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/forhumanz/smoll/backend/internal/contracts"
)

// ErrNotEnoughCandidates means fewer than Size admissible actions exist, so no
// valid shortlist can be requested from the LLM. The caller uses the fallback.
var ErrNotEnoughCandidates = errors.New("not enough admissible actions for a shortlist")

// SystemPrompt is the instruction block sent with every shortlist request
// (runbook section 7, drafted for Phase 2 T2.2). It is in French, like the runbook.
const SystemPrompt = `Tu sélectionnes exactement 5 activités parmi le catalogue fourni.
Tu ne crées jamais d'activité : tu utilises uniquement les IDs du catalogue fourni.
Tu respectes le contexte et les contraintes déclarés.
Les 5 IDs doivent être distincts.
Si le contexte est insuffisant, favorise des activités courtes, accessibles et à faible risque.
Tu renvoies exclusivement un JSON valide, sans texte avant ni après, de la forme :
{"candidate_ids": ["id1", "id2", "id3", "id4", "id5"], "reason": "explication courte"}`

// OutputSchema is the JSON schema the model output must follow. It is sent with
// the request (structured outputs), so the model cannot return another shape.
// Shortlist.Validate still checks the answer: IDs, duplicates and admissibility
// are not expressed in the schema.
var OutputSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "candidate_ids": {"type": "array", "items": {"type": "string"}, "minItems": 5, "maxItems": 5},
    "reason": {"type": "string"}
  },
  "required": ["candidate_ids", "reason"],
  "additionalProperties": false
}`)

// candidate is the compact view of an admissible action sent to the model.
type candidate struct {
	ID              string   `json:"id"`
	Title           string   `json:"title"`
	Description     string   `json:"description"`
	DurationMinutes int      `json:"duration_minutes"`
	Intensity       string   `json:"intensity"`
	Categories      []string `json:"categories"`
	Tags            []string `json:"tags"`
}

// userPayload is the JSON document placed in the user message.
type userPayload struct {
	Context    contracts.Context `json:"context"`
	Candidates []candidate       `json:"candidates"`
}

// UserMessage builds the user message: the normalised context and the
// admissible actions, in catalogue order. Only admissible actions are included,
// so the model cannot select an action the compatibility filter rejected.
func UserMessage(ctx contracts.Context, admissible []contracts.Action) (string, error) {
	if len(admissible) < Size {
		return "", fmt.Errorf("%w: have %d, need %d", ErrNotEnoughCandidates, len(admissible), Size)
	}

	payload := userPayload{Context: ctx, Candidates: make([]candidate, 0, len(admissible))}
	for _, a := range admissible {
		payload.Candidates = append(payload.Candidates, candidate{
			ID:              a.ID,
			Title:           a.Title,
			Description:     a.Description,
			DurationMinutes: a.DurationMinutes,
			Intensity:       a.Intensity,
			Categories:      a.Categories,
			Tags:            a.Tags,
		})
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("encode shortlist request: %w", err)
	}
	return string(raw), nil
}
