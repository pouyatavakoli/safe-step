package database_test

import (
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/database"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

func TestMigrate_Twice(t *testing.T) {
	db := testutil.NewDB(t)
	if err := database.Migrate(db); err != nil {
		t.Fatalf("second Migrate() returned error: %v", err)
	}
}
