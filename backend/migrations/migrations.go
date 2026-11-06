// Package migrations embeds the SQL schema so the API can migrate on start.
package migrations

import "embed"

// FS contains all ordered migration files.
//
//go:embed *.sql
var FS embed.FS
