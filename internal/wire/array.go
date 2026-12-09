package wire

// Array is a map with string keys that keeps insertion order. The zero value is empty and ready to use.
type Array struct {
	keys   []string
	values map[string]any
}

// Set stores v under key; an existing key keeps its position.
func (a *Array) Set(key string, v any) {
	if a.values == nil {
		a.values = map[string]any{}
	}
	if _, ok := a.values[key]; !ok {
		a.keys = append(a.keys, key)
	}
	a.values[key] = v
}

// Get returns the value stored under key.
func (a *Array) Get(key string) (any, bool) {
	if a == nil {
		return nil, false
	}
	v, ok := a.values[key]
	return v, ok
}

// Keys returns the keys in insertion order.
func (a *Array) Keys() []string {
	if a == nil {
		return nil
	}
	return append([]string(nil), a.keys...)
}

// Len returns the number of entries.
func (a *Array) Len() int {
	if a == nil {
		return 0
	}
	return len(a.keys)
}

// Merge copies b into a: values under keys a already has are overwritten in place, new keys are appended.
func (a *Array) Merge(b *Array) {
	for _, key := range b.Keys() {
		a.Set(key, b.values[key])
	}
}

// Union copies b into a with += semantics: a's existing keys win.
func (a *Array) Union(b *Array) {
	for _, key := range b.Keys() {
		if _, ok := a.Get(key); !ok {
			a.Set(key, b.values[key])
		}
	}
}

// Map returns the entries as an unordered map.
func (a *Array) Map() map[string]any {
	m := make(map[string]any, a.Len())
	for _, key := range a.Keys() {
		m[key] = a.values[key]
	}
	return m
}
