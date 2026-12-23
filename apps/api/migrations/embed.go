// Package migrations embeds the SQL migrations, so cmd/migrate can apply them
// from a container image that holds nothing but its own binary.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
