package migrations

import (
	_ "embed"
)

//go:embed table.sql
var Schema string
