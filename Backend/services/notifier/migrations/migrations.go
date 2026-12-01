// Package migrations embeds the notifier schema.
package migrations

import "embed"

// Files holds the SQL migrations, applied in name order.
//
//go:embed *.sql
var Files embed.FS
