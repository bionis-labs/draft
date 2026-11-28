package filestore_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bionis-labs/draft/domain"
	"github.com/bionis-labs/draft/drivers/filestore"
)

func benchStore(b *testing.B, pages int) *filestore.Store {
	b.Helper()
	store, err := filestore.Open(b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	text := strings.Repeat("a line of scratch text that is typical\n", 50)
	for i := range pages {
		page := domainNote(b, fmt.Sprintf("p-%05d", i), text)
		if err := store.Save(b.Context(), page); err != nil {
			b.Fatal(err)
		}
	}
	return store
}

func BenchmarkList(b *testing.B) {
	for _, n := range []int{50, 500, 2000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			store := benchStore(b, n)
			b.ResetTimer()
			for range b.N {
				if _, err := store.List(b.Context()); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func domainNote(b *testing.B, raw, text string) domain.Page {
	b.Helper()
	id, err := domain.ParsePageID(raw)
	if err != nil {
		b.Fatal(err)
	}
	body, err := domain.ParseBody(text)
	if err != nil {
		b.Fatal(err)
	}
	return domain.NewNote(id).Edit(body)
}
