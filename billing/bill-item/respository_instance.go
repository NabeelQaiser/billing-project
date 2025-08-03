package billitem

import "encore.dev/storage/sqldb"

func GetRepository(db *sqldb.Database) (repo Repository) {
	repo = newPGRepository(db)

	return
}
