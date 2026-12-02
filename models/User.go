package models

// Define the attributes of a user.
type User struct {
	ID     int
	Name   string
	psw    string
	Groups []Group
}

// Return a user in the memory.
func CreateNewUser(id int, name string, groups []Group, password string) *User {
	return &User{ID: id, Name: name, Groups: groups, psw: password}
}

// Return the pointer of the wanted group in memory from user's attribute "Groups".
func (user *User) GetGroup(groupName string) *Group {
	for _, group := range user.Groups {
		if group.Name == groupName {
			return &group
		}
	}
	return nil
}

// Return if the group is in user's attribute "Groups" or not.
func (user *User) InGroup(groupName string) bool {
	if user.Groups != nil {
		for _, group := range user.Groups {
			if group.Name == groupName {
				return true
			}
		}
	}
	return false
}

// Add a wanted group in user's attribute "Groups".
func (user *User) AddGroup(group *Group) bool {
	if group == nil {
		return false
	}

	if user.InGroup(group.Name) {
		return false
	}

	user.Groups = append(user.Groups, *group)
	return true
}

// Remove a wanted group from user's attribute "Groups".
func (user *User) RemoveGroupFromUser(group *Group) *Group {
	for index, userGroup := range user.Groups {
		if userGroup == *group {
			user.Groups = append(user.Groups[:index], user.Groups[index+1:]...)
			return group
		}
	}
	return nil
}
