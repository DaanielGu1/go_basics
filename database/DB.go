// Ok

package database

import (
	"Treino-em-go/tools"
	"Treino-em-go/models"
)

// Defines database attributes
type DB struct {
	users  *tools.SLL[*models.User]
	groups *tools.SLL[*models.Group]
}

// Creates a database in memory
var Database = &DB{
	users:  &tools.SLL[*models.User]{},
	groups: &tools.SLL[*models.Group]{},
}
