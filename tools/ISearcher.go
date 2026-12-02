package tools

// Defines searcher signatures.
type ISearcher[T any] interface {
	Search(data T, index int)
	EarlyStop() bool
}

// Defines simple searcher signatures
type ISimpleSearcher[T any] interface {
	Check(data T) bool
}