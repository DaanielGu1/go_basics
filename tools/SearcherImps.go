package tools

import "Treino-em-go/models"

// ---- Interface used for comparation of different types ---- \\

// Define that any struct that applies the method "equals" can access the "Comparable" type.
type Comparable[T any] interface {
	equals(other T) bool
}

// ---- Type User ---- \\

// Define the comparable of a user.
type UserComparable struct {
	user *models.User
}

// Return a "UserComparable" in memory.
func NewUserComparable(userCmp *models.User) *UserComparable {
	return &UserComparable{user: userCmp}
}

// Return if the two users match in their own attributes.
func (cmp *UserComparable) equals(userCmp *models.User) bool {
	return cmp.user == userCmp
}

// ---- Type Group ---- \\

// Define the comparable of a group.
type GroupComparable struct {
	group *models.Group
}

// Return a "GroupComparable" in memory.
func NewGroupComparable(groupCmp *models.Group) *GroupComparable {
	return &GroupComparable{group: groupCmp}
}

// Return if the two groups match in their own attributes.
func (cmp *GroupComparable) equals(groupCmp *models.Group) bool {
	return cmp.group == groupCmp
}

// ---- Type Int (for tests) ---- \\

// Define the comparable of an integer.
type IntComparable struct {
	number int
}

// Return a "IntComparable" in memory.
func NewIntComparable(num int) *IntComparable {
	return &IntComparable{number: num}
}

// Return if the two integer numbers match.
func (cmp *IntComparable) equals(other int) bool {
	return cmp.number == other
}

// ---- Type String (for tests) ---- \\

// Define the comparable of a string.
type StringComparable struct {
	str string
}

// Return a "StringComparable" in memory.
func NewStringComparable(stringCmp string) *StringComparable {
	return &StringComparable{
		str: stringCmp,
	}
}

// Return if the two string values match.
func (cmp *StringComparable) equals(other string) bool {
	return cmp.str == other
}

// ---- Searcher generic implementations ---- \\

// 1. First Searcher \\

// Define the attributes of a "FindFirstSearcher".
type FindFirstSearcher[T any] struct {
	flag bool
	index int
	obj Comparable[T]
}

// Return a "FindFirstSearcher" in memory.
func NewFindFirstSearcher[T any](comparator Comparable[T]) *FindFirstSearcher[T] {
	return &FindFirstSearcher[T]{flag: false, obj: comparator}
}

// Change the attributes of the "FindFirstSearcher" based on the value of the comparable.
func (searcher *FindFirstSearcher[T]) Search(other T, index int) {
	if searcher.obj.equals(other) {
		searcher.flag = true
		searcher.index = index
	}
}

// Return if the value "obj" of the "FindFirstSearcher" matches with the wanted data.
func (searcher *FindFirstSearcher[T]) Check(other T) bool {
	return searcher.obj.equals(other)
}

// Return the bool value of the "FindFirstSearcher" flag.
func (searcher *FindFirstSearcher[T]) EarlyStop() bool {
	return searcher.flag
}

// Return the index of the wanted "FindFirstSearcher".
func (searcher *FindFirstSearcher[T]) GetIndex() int {
	return searcher.index
}

// 2. All Searchers \\

// Defines FindAllSearcher attributes.
type FindAllSearcher[T any] struct {
	flag bool
	index []int
	obj Comparable[T]
}

// Creates a FindAllSearcher in memory.
func NewFindAll[T any](comparator Comparable[T]) *FindAllSearcher[T] {
	return &FindAllSearcher[T] {
		flag: false,
		obj: comparator,
		index: []int{},
	}
}

// Verifies if the searcher's element is equal to the one being compared and store element appearance indexes in the searcher.
func (searcher *FindAllSearcher[T]) Search(other T, index int) {
	if searcher.obj.equals(other) {
		searcher.flag = true
		searcher.index = append(searcher.index, index)
	}
}

// Verifies if the searcher's element is equal to the compared element.
func (searcher *FindAllSearcher[T]) Check(other T) bool {
	return searcher.obj.equals(other)
}

// Returns false so the searcher will run through all the list.
func (searcher *FindAllSearcher[T]) EarlyStop() bool {
	return false
}

// Returns searcher's stored indexes.
func (searcher *FindAllSearcher[T]) GetIndex() []int {
	return searcher.index
}