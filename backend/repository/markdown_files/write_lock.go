package markdown_files

import "sync"

var writeMu sync.Mutex

func WithWriteLock(fn func() error) error {
	writeMu.Lock()
	defer writeMu.Unlock()
	return fn()
}

type LockedMarkdownFileRepository struct {
	repo *MarkdownFileRepository
}

func (r *MarkdownFileRepository) WithWriteLock(fn func(*LockedMarkdownFileRepository) error) error {
	return WithWriteLock(func() error {
		return fn(&LockedMarkdownFileRepository{repo: r})
	})
}
