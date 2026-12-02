package models

// Define the attributes of a group.
type Group struct {
	ID   int
	Name string
}

// Return a group in the memory.
func CreateNewGroup(id int, groupName string) *Group {
	return &Group{ID: id, Name: groupName}
}
