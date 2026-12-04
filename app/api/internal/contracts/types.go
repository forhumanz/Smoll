// Package contracts defines the data contract shared by the Go API and its
// consumers. It intentionally contains only types: behaviour belongs to the
// services that implement the decision pipeline.
package contracts

import "time"

// Unknown is the explicit value used when a context signal is not available.
// Missing values must never be replaced by an inferred fact.
const Unknown = "unknown"

// Action is one entry of the static action catalogue (~25 actions in Phase 1).
type Action struct {
	ID              string   `json:"id"`
	Title           string   `json:"title"`
	Description     string   `json:"description"`
	DurationMinutes int      `json:"duration_minutes"`
	Location        []string `json:"location"`
	Intensity       string   `json:"intensity"`
	Equipment       []string `json:"equipment"`
	Categories      []string `json:"categories"`
	Constraints     []string `json:"constraints"`
	Tags            []string `json:"tags"`
}

// Context holds the signals used by the decision pipeline. Absent or unknown
// signals use the explicit Unknown value.
type Context struct {
	TimeOfDay        string `json:"time_of_day"`
	Location         string `json:"location"`
	Availability     string `json:"availability"`
	SedentaryMinutes *int   `json:"sedentary_minutes,omitempty"`
	RecentActivity   string `json:"recent_activity"`
	OutdoorAccess    string `json:"outdoor_access"`
	WithOtherPeople  string `json:"with_other_people"`
	// Weather is the current outdoor condition: "sunny", "cloudy", "rainy",
	// "snowy", "stormy" or "unknown". When it is rainy, snowy or stormy,
	// outdoor-only actions are rejected even if outdoor_access is "yes".
	Weather string `json:"weather,omitempty"`
	// Hot is true when the temperature is >= 30°C.
	Hot bool `json:"hot,omitempty"`
	// Cold is true when the temperature is <= 5°C.
	Cold bool `json:"cold,omitempty"`
	// Windy is true when the wind speed is >= 40 km/h. Windy blocks
	// outdoor-only actions even when the sky is clear.
	Windy bool `json:"windy,omitempty"`
}

// DecisionRequest is the payload of POST /api/decision.
type DecisionRequest struct {
	UserID  string  `json:"user_id"`
	Context Context `json:"context"`
	// PersonaID is optional: "intense", "calm" or "social". When absent, no
	// persona preference is applied to the candidates.
	PersonaID string `json:"persona_id,omitempty"`
}

// PresentedAction is the compact action shape shown by the frontend.
type PresentedAction struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// BetaParams holds the parameters of one (user, context, action) model entry.
// Both parameters start at 1 (Phase 1, T1.8).
type BetaParams struct {
	Alpha float64 `json:"alpha"`
	Beta  float64 `json:"beta"`
}

// ResponseType is the observed user feedback; it is not a claim that the
// action was actually performed.
type ResponseType string

const (
	ResponseCompleted ResponseType = "completed"
	ResponseSelected  ResponseType = "selected"
	ResponseDeclined  ResponseType = "declined"
	ResponseExpired   ResponseType = "expired"
)

// FeedbackEvent records feedback attached to a decision after the fact.
type FeedbackEvent struct {
	Response         ResponseType `json:"response"`
	SelectedActionID string       `json:"selected_action_id,omitempty"`
	RecordedAt       time.Time    `json:"recorded_at"`
}

// DecisionTrace exposes the steps really executed by the engine. Feedback and
// beta_after are populated when the trace is read after a feedback event;
// they are absent from the immediate POST /api/decision response.
//
// Shortlist fields:
//   - CandidateIDs and ValidatedIDs both hold the final shortlist: the five
//     admissible action IDs given to the bandit, whoever supplied them.
//   - LLMValidatedIDs lists the IDs of that shortlist that came from the LLM
//     and passed validation, in the model's order.
//   - FallbackFilledIDs lists the IDs of that shortlist added by the
//     deterministic fallback.
//   - RejectedIDs lists the LLM IDs removed by validation or because they were
//     recently proposed.
//   - RecentActionIDs lists the recently presented action IDs taken into
//     account for this user, most recent first.
//
// LLMUsed is true only when the shortlist is exactly the five validated IDs
// returned by the LLM (FallbackFilledIDs is empty). A shortlist completed by
// the fallback, or produced without the LLM, has LLMUsed false and a
// FallbackReason.
type DecisionTrace struct {
	ContextKey        string                `json:"context_key"`
	LLMUsed           bool                  `json:"llm_used"`
	FallbackReason    string                `json:"fallback_reason,omitempty"`
	CandidateIDs      []string              `json:"candidate_ids"`
	ValidatedIDs      []string              `json:"validated_ids"`
	LLMValidatedIDs   []string              `json:"llm_validated_ids,omitempty"`
	FallbackFilledIDs []string              `json:"fallback_filled_ids,omitempty"`
	RejectedIDs       []string              `json:"rejected_ids,omitempty"`
	RecentActionIDs   []string              `json:"recent_action_ids,omitempty"`
	BetaBefore        map[string]BetaParams `json:"beta_before"`
	Samples           map[string]float64    `json:"samples,omitempty"`
	SelectedIDs       []string              `json:"selected_ids"`
	Feedback          *FeedbackEvent        `json:"feedback,omitempty"`
	BetaAfter         map[string]BetaParams `json:"beta_after,omitempty"`
}

// DecisionResponse is the payload of POST /api/decision.
type DecisionResponse struct {
	DecisionID       string            `json:"decision_id"`
	CandidateActions []string          `json:"candidate_actions"`
	PresentedActions []PresentedAction `json:"presented_actions"`
	Reason           string            `json:"reason"`
	Trace            DecisionTrace     `json:"trace"`
}

// FeedbackRequest is the payload of POST /api/feedback.
// SelectedActionID is required to attribute a decline to a precise option;
// without it the decline is recorded but no Beta parameter is updated.
type FeedbackRequest struct {
	DecisionID       string       `json:"decision_id"`
	Response         ResponseType `json:"response"`
	SelectedActionID string       `json:"selected_action_id,omitempty"`
}

// FeedbackAck is the payload of POST /api/feedback.
type FeedbackAck struct {
	DecisionID string        `json:"decision_id"`
	Feedback   FeedbackEvent `json:"feedback"`
}

// ActionsResponse is the payload of GET /api/actions.
type ActionsResponse struct {
	Actions []Action `json:"actions"`
}

// DemoAck is the payload of POST /api/demo/reset and POST /api/demo/seed.
type DemoAck struct {
	Reset  bool `json:"reset,omitempty"`
	Seeded bool `json:"seeded,omitempty"`
}

// APIError is the uniform error payload of every route.
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// DecisionSummary is one entry of GET /api/history.
type DecisionSummary struct {
	DecisionID string        `json:"decision_id"`
	CreatedAt  time.Time     `json:"created_at"`
	ContextKey string        `json:"context_key"`
	Trace      DecisionTrace `json:"trace"`
}

// HistoryResponse is the payload of GET /api/history?user_id=...
type HistoryResponse struct {
	UserID    string            `json:"user_id"`
	Decisions []DecisionSummary `json:"decisions"`
}

// ActionStats is one (context, action) model entry exposed by GET /api/stats.
type ActionStats struct {
	ContextKey string  `json:"context_key"`
	ActionID   string  `json:"action_id"`
	Alpha      float64 `json:"alpha"`
	Beta       float64 `json:"beta"`
}

// StatsResponse is the payload of GET /api/stats?user_id=...
type StatsResponse struct {
	UserID string        `json:"user_id"`
	Params []ActionStats `json:"params"`
}

// DemoOption identifies a selectable demo context or persona. The demo offers
// the 3 contexts and 3 personas of the frontend simulation.
type DemoOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// DemoConfig is the payload of GET /api/demo/config.
type DemoConfig struct {
	Contexts []DemoOption `json:"contexts"`
	Personas []DemoOption `json:"personas"`
}

// WeatherResponse is the payload of GET /api/weather.
type WeatherResponse struct {
	Condition   string  `json:"condition"`
	Temperature float64 `json:"temperature_c"`
	WindSpeed   float64 `json:"wind_speed_kmh"`
	Description string  `json:"description"`
	// OutdoorFriendly is true when the condition allows outdoor actions.
	OutdoorFriendly bool   `json:"outdoor_friendly"`
	// Signals derived from the raw reading, for the decision pipeline.
	Hot   bool `json:"hot"`
	Cold  bool `json:"cold"`
	Windy bool `json:"windy"`
	// Weather is the condition string accepted by the decision context.
	Weather       string `json:"weather"`
	FetchedAt     string `json:"fetched_at"`
}
