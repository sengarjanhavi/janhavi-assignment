package challenge_registry

import "html/template"

// ChallengeBuilder provides a fluent API for building challenges
type ChallengeBuilder struct {
	challenge *JSChallenge
}

// NewChallengeBuilder creates a new builder
func NewChallengeBuilder() *ChallengeBuilder {
	return &ChallengeBuilder{
		challenge: &JSChallenge{},
	}
}

func (b *ChallengeBuilder) WithID(id string) *ChallengeBuilder {
	b.challenge.ID = id
	return b
}

func (b *ChallengeBuilder) WithCode(code string) *ChallengeBuilder {
	b.challenge.Code = template.JS(code)
	return b
}

func (b *ChallengeBuilder) WithCategory(cat Category) *ChallengeBuilder {
	b.challenge.Category = cat
	return b
}

func (b *ChallengeBuilder) WithName(name string) *ChallengeBuilder {
	b.challenge.Name = name
	return b
}

func (b *ChallengeBuilder) WithTags(tags ...string) *ChallengeBuilder {
	b.challenge.Tags = tags
	return b
}

func (b *ChallengeBuilder) Build() *JSChallenge {
	return b.challenge
}

// RegistryBuilder helps register multiple challenges at once
type RegistryBuilder struct {
	builders []*ChallengeBuilder
}

// NewRegistryBuilder creates a new registry builder
func NewRegistryBuilder() *RegistryBuilder {
	return &RegistryBuilder{
		builders: make([]*ChallengeBuilder, 0),
	}
}

func (rb *RegistryBuilder) AddBuilder(b *ChallengeBuilder) *RegistryBuilder {
	rb.builders = append(rb.builders, b)
	return rb
}

// RegisterAll registers all challenges to the global registry
func (rb *RegistryBuilder) RegisterAll() {
	reg := GetChallengeRegistry()
	for _, b := range rb.builders {
		reg.Register(b.Build())
	}
}
