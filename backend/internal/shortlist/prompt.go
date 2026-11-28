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
Si un persona est fourni, sa description définit les goûts de la personne : choisis les actions qui lui correspondent, sans inventer d'autre préférence.
Évite de reproposer les actions listées dans recent_action_ids, proposées récemment à cette personne, sauf si rien d'autre ne convient.
Les 5 IDs doivent être distincts.
Si le contexte est insuffisant, favorise des activités courtes, accessibles et à faible risque.
Tu renvoies exclusivement un JSON valide, sans texte avant ni après, de la forme :
{"candidate_ids": ["id1", "id2", "id3", "id4", "id5"], "reason": "explication courte"}
Le champ reason est une seule phrase courte et neutre. Elle ne cite aucun ID, ne parle ni de persona, ni de règles, ni d'informations manquantes ou inconnues.`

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

// personaPayload is the persona of the request, as defined by internal/persona:
// its description is the definition the model works from.
type personaPayload struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

// userPayload is the JSON document placed in the user message.
type userPayload struct {
	Context         contracts.Context `json:"context"`
	Persona         *personaPayload   `json:"persona,omitempty"`
	RecentActionIDs []string          `json:"recent_action_ids"`
	Candidates      []candidate       `json:"candidates"`
}

// UserMessage builds the user message: the normalised context, the persona (when
// the request has one), the recently presented action IDs, and the admissible
// actions in the order given. Only admissible actions are included, so the
// model cannot select an action the compatibility filter rejected.
func UserMessage(in Input) (string, error) {
	if len(in.Admissible) < Size {
		return "", fmt.Errorf("%w: have %d, need %d", ErrNotEnoughCandidates, len(in.Admissible), Size)
	}

	payload := userPayload{
		Context:         in.Context,
		RecentActionIDs: nonNil(in.RecentIDs),
		Candidates:      make([]candidate, 0, len(in.Admissible)),
	}
	if in.Persona != nil {
		payload.Persona = &personaPayload{
			ID:          in.Persona.ID,
			Label:       in.Persona.Label,
			Description: in.Persona.Description,
		}
	}
	for _, a := range in.Admissible {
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

// nonNil returns ids, or an empty slice, so the JSON array is never null.
func nonNil(ids []string) []string {
	if ids == nil {
		return []string{}
	}
	return ids
}
