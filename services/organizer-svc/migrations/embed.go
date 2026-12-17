// Package migrations embeds organizer-svc's schema (spec §8a: migrations ship
// inside the binary and run at start under an advisory lock).
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
