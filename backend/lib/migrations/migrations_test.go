package migrations

import (
	"embed"
	"errors"
	"io/fs"
	"testing"
)

func TestNewSourceRejectsMissingMigrationsDir(t *testing.T) {
	drv, err := NewSource(embed.FS{})
	if drv != nil {
		t.Fatalf("NewSource вернул драйвер, ожидается nil")
	}
	if err == nil {
		t.Fatal("NewSource: ожидалась ошибка")
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("ошибка = %v, ожидается обёрнутая fs.ErrNotExist", err)
	}
}
