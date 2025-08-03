package db

import (
	"encore.dev/storage/sqldb"
)

var (
	DbInstance = sqldb.NewDatabase("billing", sqldb.DatabaseConfig{
		Migrations: "migrations",
	})
)
