package syncx

import "testing"

func TestMap(t *testing.T) {
	var m Map[string, int]
	if _, ok := m.Load("a"); ok {
		t.Fatal("empty map should miss")
	}
	m.Store("a", 1)
	if v, ok := m.Load("a"); !ok || v != 1 {
		t.Fatalf("got %v %v", v, ok)
	}
	if v, loaded := m.LoadOrStore("a", 2); !loaded || v != 1 {
		t.Fatalf("got %v %v", v, loaded)
	}
	if v, loaded := m.LoadOrStore("b", 2); loaded || v != 2 {
		t.Fatalf("got %v %v", v, loaded)
	}
	sum := 0
	m.Range(func(_ string, v int) bool { sum += v; return true })
	if sum != 3 {
		t.Fatalf("sum %d", sum)
	}
	m.Delete("a")
	if _, ok := m.Load("a"); ok {
		t.Fatal("deleted key should miss")
	}
}

func TestPool(t *testing.T) {
	p := Pool[*int]{New: func() *int { return new(int) }}
	v := p.Get()
	*v = 3
	p.Put(v)
	if got := p.Get(); got == nil {
		t.Fatal("nil from pool")
	}
}
