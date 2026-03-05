package datasource

import (
	"context"
	"fmt"
	"sync"
)

// Registry holds all registered data sources.
type Registry struct {
	sources map[string]DataSource
}

// NewRegistry creates a registry. Sources are added via Register.
func NewRegistry() *Registry {
	return &Registry{
		sources: make(map[string]DataSource),
	}
}

// Register adds a data source to the registry.
func (r *Registry) Register(source DataSource) {
	r.sources[source.ID()] = source
}

// Get returns a data source by ID.
func (r *Registry) Get(id string) (DataSource, error) {
	source, ok := r.sources[id]
	if !ok {
		return nil, fmt.Errorf("unknown data source %q", id)
	}
	return source, nil
}

// All returns all registered data sources.
func (r *Registry) All() []DataSource {
	sources := make([]DataSource, 0, len(r.sources))
	for _, s := range r.sources {
		sources = append(sources, s)
	}
	return sources
}

// SearchAll fans out a search query to all configured sources concurrently.
func (r *Registry) SearchAll(ctx context.Context, query string) ([]DatasetMeta, error) {
	var (
		mu      sync.Mutex
		results []DatasetMeta
		errs    []error
		wg      sync.WaitGroup
	)

	for _, source := range r.sources {
		if !source.IsConfigured() {
			continue
		}
		wg.Add(1)
		go func(s DataSource) {
			defer wg.Done()
			datasets, err := s.Search(ctx, query)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", s.Name(), err))
				return
			}
			results = append(results, datasets...)
		}(source)
	}

	wg.Wait()

	if len(results) == 0 && len(errs) > 0 {
		return nil, errs[0]
	}

	return results, nil
}
