package markdown_files

import (
	"errors"
	"testing"
	"time"
)

func TestWithWriteLockReleasesAfterPanic(t *testing.T) {
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = WithWriteLock(func() error {
			panic("write-lock-boom")
		})
	}()
	if recovered != "write-lock-boom" {
		t.Fatalf("recovered = %v, ожидается write-lock-boom", recovered)
	}

	done := make(chan error, 1)
	go func() {
		done <- WithWriteLock(func() error { return nil })
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("WithWriteLock после паники: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("блокировка не освобождена после паники")
	}

	sentinel := errors.New("callback error")
	if err := WithWriteLock(func() error { return sentinel }); !errors.Is(err, sentinel) {
		t.Fatalf("WithWriteLock вернул %v, ожидается sentinel", err)
	}
}
