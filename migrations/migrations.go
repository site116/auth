package migrations

import "embed"

// Files contains the SQL migrations for the service.
//
//go:embed *.sql
var Files embed.FS
