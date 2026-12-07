package plugin

// Registry stores plugin factories before the application starts.
//
// Registration is compile-time: the application composition layer imports the
// generated registry and passes it to app.New. This avoids Go's runtime plugin
// loading limitations while keeping plugin packages independent.
type Registry struct {
	factories []Factory
}

func NewRegistry() *Registry {
	return &Registry{}
}

func (r *Registry) Add(factory Factory) {
	if factory == nil {
		panic("plugin: nil factory")
	}

	r.factories = append(r.factories, factory)
}

func (r *Registry) Factories() []Factory {
	out := make([]Factory, len(r.factories))
	copy(out, r.factories)
	return out
}

func (r *Registry) Len() int {
	return len(r.factories)
}
