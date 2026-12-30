package postgresmigrations

import "embed"

// Files contains the ordered PostgreSQL schema migrations.
//
//go:embed [0-9][0-9][0-9][0-9]_*.sql
var Files embed.FS
