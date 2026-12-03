package migrate

import (
	"context"

	"github.com/urutau-ltd/git-cone/pkg/db"
)

const (
	accessTokenLastUsedName    = "access token last used"
	accessTokenLastUsedVersion = 4
)

var accessTokenLastUsed = Migration{
	Name:    accessTokenLastUsedName,
	Version: accessTokenLastUsedVersion,
	Migrate: func(ctx context.Context, tx *db.Tx) error {
		return migrateUp(ctx, tx, accessTokenLastUsedVersion, accessTokenLastUsedName)
	},
	Rollback: func(ctx context.Context, tx *db.Tx) error {
		return migrateDown(ctx, tx, accessTokenLastUsedVersion, accessTokenLastUsedName)
	},
}
