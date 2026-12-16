package store

type Book2 struct {
	ISBN  string
	Title string
	Year  int
}

type Member struct {
	Id   int
	Name string
}

type Repo[K comparable, V any] struct {
	items map[K]V
}

func NewRepo[K comparable, V any]() *Repo[K, V] {
	return &Repo[K, V]{items: make(map[K]V)}
}

func (r *Repo[K, V]) Put(k K, v V) { r.items[k] = v }

func (r *Repo[K, V]) Get(k K) (V, bool) {
	v, ok := r.items[k]
	return v, ok
}

func (r *Repo[K, V]) Delete(k K) { delete(r.items, k) }
func (r *Repo[K, V]) Len() int   { return len(r.items) }
