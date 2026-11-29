package demo

import (
	"github.com/forhumanz/smoll/app/api/internal/contracts"
	"github.com/forhumanz/smoll/app/api/internal/persona"
)

// Config returns the selectable demo contexts and personas. The contexts are
// the three of the frontend simulation (office, home, family); the personas
// come from internal/persona, so the two lists cannot drift from the engine.
func Config() contracts.DemoConfig {
	personas := persona.All()
	cfg := contracts.DemoConfig{
		Contexts: []contracts.DemoOption{
			{ID: "office", Label: "Office"},
			{ID: "home", Label: "Home"},
			{ID: "family", Label: "Family"},
		},
		Personas: make([]contracts.DemoOption, 0, len(personas)),
	}
	for _, p := range personas {
		cfg.Personas = append(cfg.Personas, contracts.DemoOption{ID: p.ID, Label: p.Label})
	}
	return cfg
}
