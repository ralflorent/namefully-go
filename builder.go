package namefully

// NameBuilder collects Name values and builds a Namefully instance.
type NameBuilder struct {
	names []Name
	opts  []Option
}

// NewBuilder creates a NameBuilder with optional configuration.
func NewBuilder(opts ...Option) *NameBuilder {
	return &NameBuilder{opts: opts}
}

// Add appends one or more Name values to the builder.
func (b *NameBuilder) Add(names ...Name) *NameBuilder {
	b.names = append(b.names, names...)
	return b
}

// AddFirst inserts a Name at the beginning.
func (b *NameBuilder) AddFirst(name Name) *NameBuilder {
	b.names = append([]Name{name}, b.names...)
	return b
}

// AddLast appends a Name at the end.
func (b *NameBuilder) AddLast(name Name) *NameBuilder {
	b.names = append(b.names, name)
	return b
}

// Size returns the number of names currently in the builder.
func (b *NameBuilder) Size() int { return len(b.names) }

// Remove removes the first occurrence of a Name with matching value and type.
func (b *NameBuilder) Remove(name Name) bool {
	for i, n := range b.names {
		if n.Value == name.Value && n.Type == name.Type {
			b.names = append(b.names[:i], b.names[i+1:]...)
			return true
		}
	}
	return false
}

// RemoveFirst removes and returns the first Name, or nil if empty.
func (b *NameBuilder) RemoveFirst() *Name {
	if len(b.names) == 0 {
		return nil
	}
	first := b.names[0]
	b.names = b.names[1:]
	return &first
}

// RemoveLast removes and returns the last Name, or nil if empty.
func (b *NameBuilder) RemoveLast() *Name {
	if len(b.names) == 0 {
		return nil
	}
	last := b.names[len(b.names)-1]
	b.names = b.names[:len(b.names)-1]
	return &last
}

// Clear removes all names from the builder.
func (b *NameBuilder) Clear() { b.names = nil }

// Build constructs a Namefully instance from the collected names.
// Returns an error if the names don't form a valid name set.
func (b *NameBuilder) Build(opts ...Option) (*Namefully, error) {
	mergedOpts := make([]Option, 0, len(b.opts)+len(opts))
	mergedOpts = append(mergedOpts, b.opts...)
	mergedOpts = append(mergedOpts, opts...)
	return New(b.names, mergedOpts...)
}
