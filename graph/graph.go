package graph

import "cmp"

type Graph[K cmp.Ordered, V any] interface {
	Insert(k K, v V)
	Delete(k K) bool
	Get(k K) (V, bool)

	Size() int
	EdgeCount() int

	Connect(from, to K) error
	Disconnect(from, to K) bool
	HasEdge(from, to K) bool

	Nodes() []K

	String() string
}