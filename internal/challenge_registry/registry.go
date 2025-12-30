package challenge_registry

import (
	"html/template"
	"sync"
)

// JSChallenge represents a bot detection challenge
type JSChallenge struct {
	ID       string      // Static ID used in code (e.g., "navigator_webdriver")
	Code     template.JS // JavaScript code to execute in browser
	Category Category
	Name     string
	Tags     []string
}

type Category string

const (
	CategoryAutomation Category = "automation"
	CategoryBrowser    Category = "browser"
	CategoryTiming     Category = "timing"
	CategoryBehavior   Category = "behavior"
)

// registry is the global singleton
var (
	registry *ChallengeRegistry
	once     sync.Once
)

// ChallengeRegistry holds all registered challenges
type ChallengeRegistry struct {
	mu         sync.RWMutex
	challenges map[string]*JSChallenge
}

// GetChallengeRegistry returns the singleton registry instance
func GetChallengeRegistry() *ChallengeRegistry {
	once.Do(func() {
		registry = &ChallengeRegistry{
			challenges: make(map[string]*JSChallenge),
		}
	})
	return registry
}

// Register adds a challenge to the registry
func (r *ChallengeRegistry) Register(c *JSChallenge) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.challenges[c.ID] = c
}

// GetChallenge retrieves a challenge by ID
func (r *ChallengeRegistry) GetChallenge(id string) (*JSChallenge, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.challenges[id]
	return c, ok
}

// GetAll returns all registered challenges
func (r *ChallengeRegistry) GetAll() []*JSChallenge {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]*JSChallenge, 0, len(r.challenges))
	for _, c := range r.challenges {
		result = append(result, c)
	}
	return result
}

// GetAllIDs returns all challenge IDs
func (r *ChallengeRegistry) GetAllIDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids := make([]string, 0, len(r.challenges))
	for id := range r.challenges {
		ids = append(ids, id)
	}
	return ids
}
