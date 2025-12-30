package collector_registry

import "html/template"

// CollectorBuilder provides a fluent API for building collectors
type CollectorBuilder struct {
	collector *Collector
}

// NewCollectorBuilder creates a new builder
func NewCollectorBuilder() *CollectorBuilder {
	return &CollectorBuilder{
		collector: &Collector{
			Fields: make([]string, 0),
		},
	}
}

func (b *CollectorBuilder) WithID(id string) *CollectorBuilder {
	b.collector.ID = id
	return b
}

func (b *CollectorBuilder) WithCode(code string) *CollectorBuilder {
	b.collector.Code = template.JS(code)
	return b
}

func (b *CollectorBuilder) WithName(name string) *CollectorBuilder {
	b.collector.Name = name
	return b
}

// WithFields sets the list of field names this collector returns.
// This is metadata for documentation - see Collector.Fields for details.
func (b *CollectorBuilder) WithFields(fields ...string) *CollectorBuilder {
	b.collector.Fields = fields
	return b
}

func (b *CollectorBuilder) Build() *Collector {
	return b.collector
}

// RegistryBuilder helps register multiple collectors at once
type RegistryBuilder struct {
	builders []*CollectorBuilder
}

// NewRegistryBuilder creates a new registry builder
func NewRegistryBuilder() *RegistryBuilder {
	return &RegistryBuilder{
		builders: make([]*CollectorBuilder, 0),
	}
}

func (rb *RegistryBuilder) AddBuilder(b *CollectorBuilder) *RegistryBuilder {
	rb.builders = append(rb.builders, b)
	return rb
}

// RegisterAll registers all collectors to the global registry
func (rb *RegistryBuilder) RegisterAll() {
	reg := GetCollectorRegistry()
	for _, b := range rb.builders {
		reg.Register(b.Build())
	}
}
