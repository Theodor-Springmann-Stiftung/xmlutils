package xmlparsing

import (
	"fmt"
	"iter"
	"sync"
)

// ParsedItem wraps an XML item with metadata and source information
type ParsedItem[T any, M any] struct {
	Item     T
	Metadata M
	Path     string
}

// XMLProvider is a generic holder for XML items of type T with metadata type M
// It provides:
// - Retrieval by unique keys (from T.Keys())
// - Retrieval by reference keys (if T implements ReferenceResolver)
// - Iteration over all items
// - Thread-safe concurrent reads
type XMLProvider[T IXMLItem, M any] struct {
	// items stores parsed items indexed by their unique keys
	// Using sync.Map for concurrent-safe access
	items sync.Map

	// array stores all items for efficient iteration
	array []ParsedItem[T, M]

	// resolver handles back-references between items
	resolver Resolver[T]

	// mu provides read-write lock for array operations
	mu sync.RWMutex
}

// NewXMLProvider creates a new XMLProvider instance
func NewXMLProvider[T IXMLItem, M any]() *XMLProvider[T, M] {
	return &XMLProvider[T, M]{
		array:    make([]ParsedItem[T, M], 0),
		resolver: *NewResolver[T](),
	}
}

// Parse unmarshals XML from the given file path and adds items to the provider
// Items are tagged with the provided metadata and file path
// Returns any unmarshalling errors
func (p *XMLProvider[T, M]) Parse(path string, metadata M, dataholder XMLRootElement[T]) error {
	// Unmarshal the XML file
	if err := UnmarshalFile(path, dataholder); err != nil {
		return fmt.Errorf("failed to unmarshal file %s: %w", path, err)
	}

	// Extract items from the root element
	newItems := dataholder.Children()

	// Store each item with its metadata
	for _, item := range newItems {
		parsedItem := ParsedItem[T, M]{
			Item:     item,
			Metadata: metadata,
			Path:     path,
		}

		// Index by all keys using sync.Map
		for _, key := range item.Keys() {
			p.items.Store(key, &parsedItem)
		}

		// Add to iteration array (needs lock)
		p.mu.Lock()
		p.array = append(p.array, parsedItem)
		p.mu.Unlock()

		// Add references if the item implements ReferenceResolver
		p.addResolvable(item)
	}

	return nil
}

// addResolvable adds item references to the resolver if the item implements ReferenceResolver
func (p *XMLProvider[T, M]) addResolvable(item T) {
	if rr, ok := any(item).(ReferenceResolver[T]); ok {
		for typeName, refs := range rr.References() {
			for _, res := range refs {
				res.Item = &item
				p.resolver.Add(typeName, res.Reference, res)
			}
		}
	}
}

// Reset clears all items, preparing the provider for fresh data ingestion
func (p *XMLProvider[T, M]) Reset() {
	// Clear sync.Map by deleting all keys
	p.items.Range(func(key, value any) bool {
		p.items.Delete(key)
		return true
	})

	// Clear array
	p.mu.Lock()
	p.array = make([]ParsedItem[T, M], 0)
	p.mu.Unlock()

	// Clear resolver
	p.resolver.Clear()
}

// Item retrieves a parsed item by its unique key
// Returns nil if the key is not found
func (p *XMLProvider[T, M]) Item(key any) *ParsedItem[T, M] {
	value, ok := p.items.Load(key)
	if !ok {
		return nil
	}
	return value.(*ParsedItem[T, M])
}

// Iterate returns an iterator over all parsed items
// The iteration is protected by a read lock
func (p *XMLProvider[T, M]) Iterate() iter.Seq[ParsedItem[T, M]] {
	return func(yield func(ParsedItem[T, M]) bool) {
		p.mu.RLock()
		defer p.mu.RUnlock()

		for _, item := range p.array {
			if !yield(item) {
				return
			}
		}
	}
}

// Filter returns an iterator over items that satisfy the filter function
// The iteration is protected by a read lock
func (p *XMLProvider[T, M]) Filter(f func(ParsedItem[T, M]) bool) iter.Seq[ParsedItem[T, M]] {
	return func(yield func(ParsedItem[T, M]) bool) {
		p.mu.RLock()
		defer p.mu.RUnlock()

		for _, item := range p.array {
			if f(item) && !yield(item) {
				return
			}
		}
	}
}

// ReverseLookup finds all items that reference the given key and type
// Uses the resolver to find back-references
func (p *XMLProvider[T, M]) ReverseLookup(typeName string, key any) ([]Resolved[T], error) {
	return p.resolver.Get(typeName, key)
}

// Count returns the total number of items in the provider
func (p *XMLProvider[T, M]) Count() int {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return len(p.array)
}

// RLock exposes the read lock for external use
func (p *XMLProvider[T, M]) RLock() {
	p.mu.RLock()
}

// RUnlock exposes the read unlock for external use
func (p *XMLProvider[T, M]) RUnlock() {
	p.mu.RUnlock()
}

// Differ compares two XMLProviders to find differences
type Differ[T IXMLItem, M any] struct {
	Left  *XMLProvider[T, M]
	Right *XMLProvider[T, M]
}

// NewDiffer creates a new Differ for comparing two providers
func NewDiffer[T IXMLItem, M any](left, right *XMLProvider[T, M]) *Differ[T, M] {
	return &Differ[T, M]{
		Left:  left,
		Right: right,
	}
}

// InLeftOnly returns items that exist in the left provider but not in the right
// Items are compared by their unique keys
func (d *Differ[T, M]) InLeftOnly() []ParsedItem[T, M] {
	result := make([]ParsedItem[T, M], 0)
	seen := make(map[*ParsedItem[T, M]]bool)

	// Check each item in left
	d.Left.items.Range(func(key, value any) bool {
		leftItem := value.(*ParsedItem[T, M])
		if _, existsInRight := d.Right.items.Load(key); !existsInRight {
			// Avoid duplicates (items can have multiple keys)
			if !seen[leftItem] {
				seen[leftItem] = true
				result = append(result, *leftItem)
			}
		}
		return true
	})

	return result
}

// InRightOnly returns items that exist in the right provider but not in the left
// Items are compared by their unique keys
func (d *Differ[T, M]) InRightOnly() []ParsedItem[T, M] {
	result := make([]ParsedItem[T, M], 0)
	seen := make(map[*ParsedItem[T, M]]bool)

	// Check each item in right
	d.Right.items.Range(func(key, value any) bool {
		rightItem := value.(*ParsedItem[T, M])
		if _, existsInLeft := d.Left.items.Load(key); !existsInLeft {
			// Avoid duplicates (items can have multiple keys)
			if !seen[rightItem] {
				seen[rightItem] = true
				result = append(result, *rightItem)
			}
		}
		return true
	})

	return result
}

// InBoth returns items that exist in both providers
// Items are compared by their unique keys
func (d *Differ[T, M]) InBoth() []ParsedItem[T, M] {
	result := make([]ParsedItem[T, M], 0)
	seen := make(map[*ParsedItem[T, M]]bool)

	// Check each item in left
	d.Left.items.Range(func(key, value any) bool {
		leftItem := value.(*ParsedItem[T, M])
		if _, existsInRight := d.Right.items.Load(key); existsInRight {
			// Use seen map to avoid duplicates (items can have multiple keys)
			if !seen[leftItem] {
				seen[leftItem] = true
				result = append(result, *leftItem)
			}
		}
		return true
	})

	return result
}
