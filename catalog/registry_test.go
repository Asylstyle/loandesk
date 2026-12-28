package catalog

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestRegistry(t *testing.T) {
	reg := NewRegistry([]Book{{0, "Go", 0}, {7, "Web", 30}})
	if reg.Total() != 2 || reg.Available() != 1 {
		t.Fatal("wrong initial counts")
	}
	if holder, ok := reg.Holder(7); !ok || holder != EarlierLoan {
		t.Fatal("expected an earlier loan for book 7")
	}
	if err := reg.Borrow(99, "Ali"); !errors.Is(err, ErrNotFound) {
		t.Errorf("borrow unknown book: %v", err)
	}
	if err := reg.Return(99, "Ali"); !errors.Is(err, ErrNotFound) {
		t.Errorf("return unknown book: %v", err)
	}
	if err := reg.Return(0, "Ali"); !errors.Is(err, ErrNotBorrowed) {
		t.Errorf("return available book: %v", err)
	}
	if err := reg.Borrow(7, "Ali"); !errors.Is(err, ErrOnLoan) {
		t.Errorf("borrow earlier loan: %v", err)
	}
	if err := reg.Borrow(0, "Ali"); err != nil {
		t.Fatal(err)
	}
	if err := reg.Borrow(0, "Dana"); !errors.Is(err, ErrOnLoan) {
		t.Errorf("second borrow: %v", err)
	}
	if err := reg.Return(0, "Dana"); !errors.Is(err, ErrNotBorrowed) {
		t.Errorf("wrong member: %v", err)
	}
	if holder, ok := reg.Holder(0); !ok || holder != "Ali" {
		t.Error("book 0 should still be with Ali")
	}
	if err := reg.Return(0, "Ali"); err != nil {
		t.Fatal(err)
	}
	if _, ok := reg.Holder(0); ok || reg.Available() != 1 {
		t.Error("book 0 should be available again")
	}
}

func TestBorrowSameBook(t *testing.T) {
	reg := NewRegistry([]Book{{ID: 42}})
	start := make(chan struct{})
	results := make(chan error, 100)
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			<-start
			results <- reg.Borrow(42, fmt.Sprintf("member%d", i))
		})
	}
	close(start)
	wg.Wait()
	close(results)

	success := 0
	for err := range results {
		if err == nil {
			success++
		} else if !errors.Is(err, ErrOnLoan) {
			t.Errorf("unexpected error: %v", err)
		}
	}
	if success != 1 || reg.Available() != 0 {
		t.Fatalf("got %d successful borrows, want 1", success)
	}
}
