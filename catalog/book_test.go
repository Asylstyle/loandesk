package catalog

import (
	"slices"
	"strings"
	"testing"
)

func TestLoadCSV(t *testing.T) {
	input := "id,title,loan_days\n0,\"Go, Part 1\",0\n7,Practice,30\n"
	books, err := LoadCSV(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	want := []Book{{0, "Go, Part 1", 0}, {7, "Practice", 30}}
	if !slices.Equal(books, want) {
		t.Fatalf("got %v, want %v", books, want)
	}
}

func TestInvalidCSV(t *testing.T) {
	const header = "id,title,loan_days\n"
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"empty file", "", "line 1:"},
		{"wrong header", "id,book,days\n", "line 1:"},
		{"missing header", "1,Go,0\n", "line 1:"},
		{"negative ID", header + "-1,Go,0", "line 2:"},
		{"decimal ID", header + "1.5,Go,0", "line 2:"},
		{"text ID", header + "x,Go,0", "line 2:"},
		{"empty title", header + "3,,0", "line 2:"},
		{"blank title", header + "3,  ,0", "line 2:"},
		{"negative days", header + "1,Go,0\n2,Web,-5", "line 3:"},
		{"text days", header + "1,Go,no", "line 2:"},
		{"fractional days", header + "1,Go,0.5", "line 2:"},
		{"missing field", header + "1,Go", "line 2:"},
		{"extra field", header + "1,Go,3,4", "line 2:"},
		{"bad quotes", header + "1,\"Go,0", "line 2:"},
		{"duplicate", header + "7,Go,0\n0,Web,2\n7,Test,0", "line 4: duplicate id 7 (first seen on line 2)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := LoadCSV(strings.NewReader(tc.input))
			if err == nil || !strings.HasPrefix(err.Error(), tc.want) {
				t.Fatalf("got %v, want error starting with %q", err, tc.want)
			}
		})
	}
}
