package migrations

import (
	"embed"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/golang-migrate/migrate/v4/source"
)

var (
	benchMigrationsSourceSink source.Driver
	benchMigrationsErrorSink  error
)

func BenchmarkMigrationsNewSource(b *testing.B) {
	b.Run("корректный источник", func(b *testing.B) {
		fsys := os.DirFS(filepath.Join("..", ".."))

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			drv, err := NewSource(fsys)
			if err != nil {
				b.Fatalf("NewSource: %v", err)
			}
			if drv == nil {
				b.Fatal("NewSource вернул nil-драйвер")
			}
			benchMigrationsSourceSink = drv
		}
	})

	b.Run("отсутствующий каталог", func(b *testing.B) {
		fsys := embed.FS{}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			drv, err := NewSource(fsys)
			if drv != nil {
				b.Fatal("NewSource вернул драйвер, ожидается nil")
			}
			if err == nil {
				b.Fatal("NewSource: ожидалась ошибка")
			}
			if !errors.Is(err, fs.ErrNotExist) {
				b.Fatalf("ошибка = %v, ожидается обёрнутая fs.ErrNotExist", err)
			}
			benchMigrationsErrorSink = err
		}
	})
}
