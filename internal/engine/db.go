// Package engine orchestrates the preview lifecycle: Up, ResetDB and Teardown.
package engine

import (
	"errors"
	"fmt"
	"strings"
)

// DB is a supported ephemeral database engine.
type DB string

// Supported databases.
const (
	Postgres DB = "postgres"
	Redis    DB = "redis"
	MySQL    DB = "mysql"
)

// ErrUnsupportedDB is returned for an unknown database name.
var ErrUnsupportedDB = errors.New("unsupported database")

// ParseDB converts a user-supplied name into a DB.
func ParseDB(s string) (DB, error) {
	switch DB(strings.ToLower(strings.TrimSpace(s))) {
	case Postgres:
		return Postgres, nil
	case Redis:
		return Redis, nil
	case MySQL:
		return MySQL, nil
	}
	return "", fmt.Errorf("parse db %q: %w", s, ErrUnsupportedDB)
}

// Image returns the pinned container image for the database.
func (d DB) Image() string {
	switch d {
	case Postgres:
		return "postgres:16"
	case Redis:
		return "redis:7"
	case MySQL:
		return "mysql:8"
	}
	return ""
}

// Port returns the default listening port for the database.
func (d DB) Port() int {
	switch d {
	case Postgres:
		return 5432
	case Redis:
		return 6379
	case MySQL:
		return 3306
	}
	return 0
}
