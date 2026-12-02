package database

import (
	"Treino-em-go/models"
	"Treino-em-go/tools"
)

func GroupsExists(db *DB, names []string) bool {
	var cont int
	
	for i := range db.groups.GetLength() {
		current := db.groups.Get(i)
	
		for index := range names {
			if current.Name == names[index] {
				cont += 1
			}
		}
	}
	if cont == len(names) {
		return true
	}
	return false
}

// Returns groups based on a slice of group names.
func ListGroupsByName(db *DB, names []string) []models.Group {
	groupList := make([]models.Group, len(names))
	
	for groupIndex := range db.groups.GetLength() {
		current := db.groups.Get(groupIndex)
		
		for _, name := range names {
			if current.Name == name {
				groupList = append(groupList, *current)
			}
		}
	}
	return groupList
}

// Returns a group based on a name.
func GetGroupByName(db *DB, name string) *models.Group {
	for i := range db.groups.GetLength() {
		current := db.groups.Get(i)
	
		if current.Name == name {
			return current
		}
	}
	return nil
}

// Creates and adds a group to the database.
func CreateGroup(db *DB, name string) bool {
	groupL := []string{name}

	if GroupsExists(db, groupL) {
		return false
	}

	id := db.groups.GetLength() + 1
	group := models.CreateNewGroup(id, name)
	db.groups.Add(group)

	return true
}

// Removes and returns a group from the database.
func (db *DB) RemoveGroup(id int) *models.Group {
	group := db.groups.Remove(id)

	return group
}

// Uses Find() on database's group list.
func (db *DB) FindGroup(searcher tools.ISearcher[*models.Group]) {
	db.groups.Find(searcher)
}
