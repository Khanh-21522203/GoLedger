package migrations

import (
	"github.com/uptrace/bun/migrate"
)

// Migrations is the global migration collection
// All migration files will register themselves with this variable
var Migrations = migrate.NewMigrations()