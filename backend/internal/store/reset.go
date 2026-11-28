package store

import "github.com/forhumanz/smoll/backend/internal/contracts"

// Reset implements Store. It removes every decision and every Beta parameter.
func (m *Memory) Reset() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.params = make(map[modelKey]map[string]contracts.BetaParams)
	m.decisions = make(map[string]*decisionRecord)
	return nil
}
