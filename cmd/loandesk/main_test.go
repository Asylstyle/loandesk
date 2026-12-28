package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	t.Chdir("../..")
	const want = `Loaded 12 books from books.csv
Records 12
Sequential 7
Channel 7
Mutex 7
Every ID seen once: true
Cancelled run stopped
Members 3 tried 12 books each
Borrowed 7, rejected 29
Available after simulation 0
Available after returns 7
`
	for _, workers := range []int{1, 2, 8} {
		var output bytes.Buffer
		if err := run(&output, "books.csv", workers, 3); err != nil {
			t.Fatal(err)
		}
		if output.String() != want {
			t.Errorf("%d workers: unexpected output:\n%s", workers, output.String())
		}
	}
}

func TestRunErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	input := "id,title,loan_days\n7,Go,0\n0,Web,2\n7,Test,0\n"
	if err := os.WriteFile("dup.csv", []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	err := run(io.Discard, "dup.csv", 1, 3)
	if err == nil || err.Error() != "dup.csv: line 4: duplicate id 7 (first seen on line 2)" {
		t.Errorf("unexpected CSV error: %v", err)
	}
	err = run(io.Discard, "dup.csv", 0, 3)
	if err == nil || !strings.Contains(err.Error(), "-workers must be at least 1, got 0") {
		t.Errorf("unexpected worker error: %v", err)
	}
	if err := run(io.Discard, "dup.csv", 1, 0); err == nil {
		t.Error("accepted zero members")
	}
	if err := run(io.Discard, "missing.csv", 1, 1); err == nil {
		t.Error("accepted a missing file")
	}
}
