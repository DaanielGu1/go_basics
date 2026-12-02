// Ok

package tools

import "errors"

// Defines singly linked list attributes.
type SLL[T any] struct {
	length int
	head   *node[T]
	tail   *node[T]
}

// Creates a sll in memory.
func NewList[T any]() *SLL[T] {
	return &SLL[T]{length: 0}
}

// Adds an element on a sll.
func (list *SLL[T]) Add(data T) {
	n := newNode(data)

	if list.length == 0 {
		list.head = n
		list.tail = n
	} else {
		list.tail.next = n
		list.tail = n
	}

	list.length++
}

// Returns sll's length.
func (list *SLL[T]) GetLength() int {
	return list.length
}

// Sets sll length
func (sll *SLL[T]) SetLength(amount int) {
	sll.length = amount
}

// Removes the element from the sll and returns it.
func (sll *SLL[T]) Remove(index int) T {
	if sll.GetLength() <= 0 {
		panic(errors.New("Empty list"))
	}

	if index < 0 {
		index = sll.GetLength() + index

		if index < 0 {
			panic(errors.New("Index out of range"))
		}
	} else if index > sll.GetLength()-1 {
		panic(errors.New("Index out of range"))
	}

	sll.SetLength(sll.GetLength() - 1)

	if index == 0 {
		data := sll.head.GetData()
		sll.head = sll.head.GetNext()

		if sll.length == 0 {
			sll.tail = nil
		}

		return data
	}

	node := sll.head.Walk(index - 1)
	data, ok := node.WalkGetData(1)
	if !ok {
		panic(errors.New("Index out of range"))
	}
	node.WalkSetNext(1)

	if index == sll.GetLength() {
		sll.tail = node
	}

	return data
}

// Sets searcher's index attribute to the element appearance indexes.
func (sll *SLL[T]) Find(searcher ISearcher[T]) {
	var currentNode = sll.head
	for index := range sll.GetLength() {
		searcher.Search(currentNode.GetData(), index)
		if searcher.EarlyStop() {
			return
		}
		currentNode = currentNode.GetNext()
	}
}

// Returns the index of the first appearance of an element.
func (sll *SLL[T]) SimpleFind(searcher ISimpleSearcher[T]) int {
	var currentNode = sll.head
	for index := range sll.GetLength() {
		if searcher.Check(currentNode.GetData()) {
			return index
		}
		currentNode = currentNode.GetNext()
	}

	return -1
}

// Return's an element on a sll based on an index.
func (sll *SLL[T]) Get(index int) T {
	if sll.GetLength() <= 0 {
		panic(errors.New("Empty list"))
	}

	if index < 0 {
		index = sll.GetLength() + index

		if index < 0 {
			panic(errors.New("Index out of range"))
		}
	} else {
		if index > sll.GetLength()-1 {
			panic(errors.New("Index out of range"))
		}
	}

	node := sll.head
	for range index {
		node = node.next
	}

	return node.data
}
