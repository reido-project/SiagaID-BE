package facilities

import "github.com/doug-martin/goqu/v9"

type repository struct {
	db *goqu.Database
}

func newRepository(db *goqu.Database) *repository {
	return &repository{db: db}
}
