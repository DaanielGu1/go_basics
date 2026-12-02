package tools

// Defines node attributes.
type node[T any] struct {
	data T
	next *node[T]
}

// Creates a node in memory.
func newNode[T any](data T) *node[T] {
	return &node[T]{data: data}
}

// Returns node data.
func (n *node[T]) GetData() T {
	return  n.data
}

// Returns node's next node.
func (n *node[T]) GetNext() *node[T] {
	return n.next
}

// Sets node's next node.
func (n *node[T]) SetNext(next *node[T]) {
	n.next = next
}

/*
	Receives an amount of steps which means how many positions ahead of the current node the wanted node is;
	uses getNext() until it reaches the wanted node;
	return the node.
*/
func (n *node[T]) Walk(steps int) *node[T] {
	if steps < 0 {
		return nil
	}
	if steps == 0 {
		return n
	}

	node := n
	for range steps {
		node = node.GetNext()
		if node == nil {
			return nil
		}
	}

	return node
}

// Walks to a node and return it's data.
func (n *node[T]) WalkGetData(steps int) (T, bool) {
	node := n.Walk(steps)
	if node != nil {
		return node.GetData(), true
	}

	return n.GetData(), false
}

// Sets current node's next attribute to the walked node's next attribute.
func (n *node[T]) WalkSetNext(steps int) bool {
	node := n.Walk(steps)
	if node == nil {
		return false
	}

	n.SetNext(node.GetNext())
	return true
}
