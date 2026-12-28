package catalog

import (
	"testing"
	"testing/synctest"
)

func TestCounts(t *testing.T) {
	snapshot := []Book{
		{42, "A", 0}, {7, "B", 30}, {0, "C", 0},
		{18, "D", 5}, {23, "E", 0}, {51, "F", 0},
	}
	cases := []struct {
		name  string
		books []Book
		want  int
	}{
		{"empty", nil, 0},
		{"all available", []Book{{1, "A", 0}, {2, "B", 0}}, 2},
		{"all on loan", []Book{{1, "A", 2}, {2, "B", 7}}, 0},
		{"only ID 0", []Book{{0, "Go", 0}}, 1},
		{"snapshot", snapshot, 4},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, workers := range []int{1, 2, 8} {
				report := Collect(Run(tc.books, workers, nil))
				if err := report.Verify(tc.books); err != nil {
					t.Fatalf("%d workers: %v", workers, err)
				}
				seq := Sequential(tc.books)
				mutex := WithMutex(tc.books, workers)
				if seq != tc.want || report.Available != tc.want || mutex != tc.want {
					t.Errorf("%d workers: got %d, %d, %d, want %d", workers, seq, report.Available, mutex, tc.want)
				}
			}
		})
	}
}

func TestVerify(t *testing.T) {
	books := []Book{{0, "Go", 0}, {7, "Web", 3}}
	bad := []Report{
		{2, 1, map[int]int{0: 1}},
		{2, 1, map[int]int{0: 2, 7: 1}},
		{2, 1, map[int]int{0: 1, 8: 1}},
		{2, 2, map[int]int{0: 1, 7: 1}},
		{3, 1, map[int]int{0: 1, 7: 1}},
	}
	for _, report := range bad {
		if report.Verify(books) == nil {
			t.Errorf("accepted invalid report: %+v", report)
		}
	}
}

func TestCancelWithoutReading(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		books := []Book{{ID: 0}, {ID: 7}, {ID: 42}}
		results := Run(books, 2, done)
		synctest.Wait()
		close(done)
		synctest.Wait()

		select {
		case _, ok := <-results:
			if ok {
				t.Error("received a result after shutdown")
			}
		default:
			t.Error("results is still open")
		}
	})
}

func TestCancelAfterOne(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		books := []Book{{ID: 0}, {ID: 7}, {ID: 42}, {ID: 18}}
		results := Run(books, 2, done)
		if _, ok := <-results; !ok {
			t.Fatal("missing first result")
		}
		close(done)
		for range results {
		}
	})
}

func TestInvalidWorkers(t *testing.T) {
	for _, n := range []int{0, -1} {
		t.Run("Run", func(t *testing.T) {
			defer expectPanic(t)
			Run(nil, n, nil)
		})
		t.Run("WithMutex", func(t *testing.T) {
			defer expectPanic(t)
			WithMutex(nil, n)
		})
	}
}

func expectPanic(t *testing.T) {
	t.Helper()
	if recover() == nil {
		t.Error("expected a panic for invalid workers")
	}
}
