// Package migrations holds the database schema.
package migrations

import _ "embed"

// shortcut: one idempotent file run at startup, use a migration tool once a table has to change.
//
//go:embed 001_auth.sql
var Schema string
