package collector_registry

import (
	"html/template"
	"sync"
)

// Collector represents a data collector that gathers browser information
type Collector struct {
	ID   string      // Static ID (e.g., "screen_data")
	Code template.JS // JavaScript code to collect data
	Name string      // Human-readable name

	// Fields lists all field names this collector returns.
	// This is metadata used for documentation and code generation.
	//
	// NOTE: This is NOT used for runtime deobfuscation. At runtime, field
	// obfuscation mappings are stored in ChallengeDetails.FieldMappings
	// (see pkg/models/challenge.go) because each session generates unique
	// obfuscated names. This field just documents what fields exist.
	Fields []string
}

// registry is the global singleton
var (
	registry *CollectorRegistry
	once     sync.Once
)

// CollectorRegistry holds all registered collectors
type CollectorRegistry struct {
	mu         sync.RWMutex
	collectors map[string]*Collector
}

// GetCollectorRegistry returns the singleton registry instance
func GetCollectorRegistry() *CollectorRegistry {
	once.Do(func() {
		registry = &CollectorRegistry{
			collectors: make(map[string]*Collector),
		}
	})
	return registry
}

// Register adds a collector to the registry
func (r *CollectorRegistry) Register(c *Collector) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.collectors[c.ID] = c
}

// GetCollector retrieves a collector by ID
func (r *CollectorRegistry) GetCollector(id string) (*Collector, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.collectors[id]
	return c, ok
}

// GetAll returns all registered collectors
func (r *CollectorRegistry) GetAll() []*Collector {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]*Collector, 0, len(r.collectors))
	for _, c := range r.collectors {
		result = append(result, c)
	}
	return result
}

// GetAllIDs returns all collector IDs
func (r *CollectorRegistry) GetAllIDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids := make([]string, 0, len(r.collectors))
	for id := range r.collectors {
		ids = append(ids, id)
	}
	return ids
}
