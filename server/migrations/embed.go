// Package migrations embeds the SQL migration files so the binary can apply
// them without the golang-migrate CLI or the source tree
// (go run ./cmd/api -migrate).
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
