package database

import (
	"Treino-em-go/models"
	"Treino-em-go/tools"
)

// Returns a user based on it's id from the database's users list.
func GetUserById(db *DB, id int) *models.User { // OK
	for i := range db.users.GetLength() {
		current := db.users.Get(i)
	
		if current.ID == id {
			return current
		}
	}
	return nil
}

// Returns the first appearance of a user with the passed name from the database's users list.
func GetUserByName(db *DB, name string) *models.User { // OK
	for i := range db.users.GetLength() {
		current := db.users.Get(i)
	
		if current.Name == name {
			return current
		}
	}
	return nil
}

// Creates and adds a user to the database.
func CreateUser(db *DB, name string, password string, groupsStr ...string) bool {
	if !GroupsExists(db, groupsStr) {
		return false
	}
	groups := ListGroupsByName(db, groupsStr)
	id := db.users.GetLength()

	user := models.CreateNewUser(id+1, name, groups, password)
	db.users.Add(user)

	return true
}

// Removes and returns a user from the database.
func (db *DB) RemoveUser(index int) *models.User { // OK
	user := db.users.Remove(index)

	return user
}

// Uses Find() on database's users list.
func (db *DB) FindUser(searcher tools.ISearcher[*models.User]) {
	db.users.Find(searcher)
}
