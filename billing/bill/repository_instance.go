package bill

import (
	"encore.dev/storage/sqldb"
)

var (
	repo Repository
)

func GetRepository(db *sqldb.Database) Repository {
	repo = newPGRepository(db)

	return repo
}
