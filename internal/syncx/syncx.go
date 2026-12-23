// Package syncx provides type-safe wrappers around sync.Map and sync.Pool.
package syncx

import "sync"

// Map is a typed sync.Map. The zero value is ready to use and must not be copied after first use.
type Map[K comparable, V any] struct {
	m sync.Map
}

func (m *Map[K, V]) Load(key K) (value V, ok bool) {
	v, ok := m.m.Load(key)
	if ok {
		value = v.(V)
	}
	return value, ok
}

func (m *Map[K, V]) Store(key K, value V) {
	m.m.Store(key, value)
}

func (m *Map[K, V]) LoadOrStore(key K, value V) (actual V, loaded bool) {
	v, loaded := m.m.LoadOrStore(key, value)
	return v.(V), loaded
}

func (m *Map[K, V]) Delete(key K) {
	m.m.Delete(key)
}

func (m *Map[K, V]) Range(f func(key K, value V) bool) {
	m.m.Range(func(k, v any) bool {
		return f(k.(K), v.(V))
	})
}

// Pool is a typed sync.Pool. New must be set before Get is called.
type Pool[T any] struct {
	New func() T
	p   sync.Pool
}

func (p *Pool[T]) Get() T {
	if v := p.p.Get(); v != nil {
		return v.(T)
	}
	return p.New()
}

func (p *Pool[T]) Put(v T) {
	p.p.Put(v)
}
