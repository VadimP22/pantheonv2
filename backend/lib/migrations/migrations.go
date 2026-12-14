package migrations

import (
	"embed"
	"fmt"

	"github.com/golang-migrate/migrate/v4/source"
	iofs "github.com/golang-migrate/migrate/v4/source/iofs"
)

const SourceName = "iofs"

func NewSource(fsys embed.FS) (source.Driver, error) {
	d, err := iofs.New(fsys, "migrations")
	if err != nil {
		return nil, fmt.Errorf("migrations: init embedded source: %w", err)
	}
	return d, nil
}
