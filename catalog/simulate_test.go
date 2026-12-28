package catalog

import (
	"errors"
	"maps"
	"os"
	"testing"
)

func TestSimulate(t *testing.T) {
	file, err := os.Open("../books.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	books, err := LoadCSV(file)
	if err != nil {
		t.Fatal(err)
	}

	var ids []int
	for _, book := range books {
		ids = append(ids, book.ID)
	}
	names := []string{"Ali", "Dana", "Mira", "Arman", "Ayan", "Timur", "Sara", "Nura"}
	for _, n := range []int{1, 3, 8} {
		reg := NewRegistry(books)
		outcomes := Simulate(reg, names[:n], ids)
		if len(outcomes) != n*len(ids) {
			t.Fatalf("%d members: got %d attempts", n, len(outcomes))
		}

		winners := make(map[int]string)
		totals := make(map[string]int)
		attempts := make(map[string]int)
		for _, outcome := range outcomes {
			member := outcome.Member
			attempts[member]++
			if outcome.Err != nil {
				if !errors.Is(outcome.Err, ErrOnLoan) {
					t.Fatal(outcome.Err)
				}
				continue
			}
			if _, ok := winners[outcome.BookID]; ok {
				t.Fatalf("book %d lent twice", outcome.BookID)
			}
			winners[outcome.BookID] = member
			totals[member]++
		}
		for _, member := range names[:n] {
			if attempts[member] != len(ids) {
				t.Errorf("%s tried %d books", member, attempts[member])
			}
		}
		for _, book := range books {
			want := EarlierLoan
			if book.Available() {
				want = winners[book.ID]
			}
			if holder, ok := reg.Holder(book.ID); !ok || holder != want {
				t.Errorf("book %d: got holder %q, want %q", book.ID, holder, want)
			}
		}
		summary := Summarize(outcomes)
		if summary.Borrowed != 7 || summary.Rejected != 12*n-7 || reg.Available() != 0 {
			t.Errorf("%d members: wrong counts: %+v", n, summary)
		}
		if !maps.Equal(summary.PerMember, totals) {
			t.Errorf("got %v, want %v", summary.PerMember, totals)
		}
	}
}
