package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext(
		"202612140001_add_jav_custody.go",
		addJavCustody,
		irreversibleMigration,
	)
}

func addJavCustody(ctx context.Context, tx *sql.Tx) error {
	return addColumnIfMissing(ctx, tx, "jav", "custody", "integer NOT NULL DEFAULT 0")
}
