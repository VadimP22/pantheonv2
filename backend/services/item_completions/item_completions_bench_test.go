package item_completions

import (
	"io"
	"log"
	"testing"

	"backend/internal/benchdb"
	"backend/lib/langseed"
	repo "backend/repository/item_registry"
)

var (
	benchItemCompletionsSink   []ItemCompletion
	benchItemCompletionIDsSink []string
)

func benchNewItemCompletions(b *testing.B) *ItemCompletionsService {
	b.Helper()

	db := benchdb.New(b)
	prevOutput := log.Writer()
	log.SetOutput(io.Discard)
	b.Cleanup(func() { log.SetOutput(prevOutput) })
	if err := langseed.Run(db); err != nil {
		b.Fatalf("langseed.Run: %v", err)
	}
	return New(repo.New(db))
}

func BenchmarkItemCompletionsWithNames(b *testing.B) {
	svc := benchNewItemCompletions(b)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, err := svc.CompletionsWithNames("бревно", 10)
		if err != nil {
			b.Fatalf("CompletionsWithNames: %v", err)
		}
		benchItemCompletionsSink = items
	}
}

func BenchmarkItemCompletions(b *testing.B) {
	svc := benchNewItemCompletions(b)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ids, err := svc.Completions("бревно", 10)
		if err != nil {
			b.Fatalf("Completions: %v", err)
		}
		benchItemCompletionIDsSink = ids
	}
}
