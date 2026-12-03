package migrations

import _ "embed"

// InitSQL is the idempotent schema applied at startup when MigrateOnBoot is enabled.
//
//go:embed 001_init.sql
var InitSQL string
