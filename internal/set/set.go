package set

import (
	"cmp"
	"slices"
)

// Set is a generic set backed by map[T]struct{}.
// A nil Set is safe for read operations (Has, Len, Slice, Sorted) and Delete;
// callers must initialize a Set with New or WithCap before calling Add.
type Set[T comparable] map[T]struct{}

// New creates a Set initialized with elems.
func New[T comparable](elems ...T) Set[T] {
	s := make(Set[T], len(elems))
	for _, elem := range elems {
		s[elem] = struct{}{}
	}
	return s
}

// WithCap creates an empty Set with pre-allocated capacity for n elements.
func WithCap[T comparable](n int) Set[T] {
	return make(Set[T], n)
}

// Add inserts elems into s. s must be initialized via New or WithCap.
func (s Set[T]) Add(elems ...T) {
	for _, elem := range elems {
		s[elem] = struct{}{}
	}
}

// Delete removes elems from s.
func (s Set[T]) Delete(elems ...T) {
	for _, elem := range elems {
		delete(s, elem)
	}
}

// Has reports whether elem is a member of s.
func (s Set[T]) Has(elem T) bool {
	_, ok := s[elem]
	return ok
}

// Len returns the number of elements in s.
func (s Set[T]) Len() int {
	return len(s)
}

// Slice returns the elements of s as an unordered slice.
func (s Set[T]) Slice() []T {
	out := make([]T, 0, len(s))
	for elem := range s {
		out = append(out, elem)
	}
	return out
}

// Sorted returns the elements of s in ascending order.
func Sorted[T cmp.Ordered](s Set[T]) []T {
	out := s.Slice()
	slices.Sort(out)
	return out
}

// Intersect returns a new Set containing elements present in both s and other.
func (s Set[T]) Intersect(other Set[T]) Set[T] {
	small, large := s, other
	if len(other) < len(s) {
		small, large = other, s
	}
	out := WithCap[T](len(small))
	for elem := range small {
		if large.Has(elem) {
			out.Add(elem)
		}
	}
	return out
}
