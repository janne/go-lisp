package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestReplEOF(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"", "Welcome to the Lisp REPL\n\n> "},
		{"(+ 1 2)\n", "Welcome to the Lisp REPL\n\n> ;Value: 3\n\n> "},
		{"(+ 1 2)", "Welcome to the Lisp REPL\n\n> ;Value: 3\n"},
		{"(+ 1\n 2)", "Welcome to the Lisp REPL\n\n> ;Value: 3\n"},
		{"(+ 1\n", "Welcome to the Lisp REPL\n\n> "},
	}
	for _, test := range tests {
		var out bytes.Buffer
		repl(strings.NewReader(test.input), &out)
		if got := out.String(); got != test.want {
			t.Errorf("repl(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("read failed")
}

func TestReplReadError(t *testing.T) {
	var out bytes.Buffer
	repl(failingReader{}, &out)
	if !strings.HasSuffix(out.String(), "ERROR: read failed\n") {
		t.Errorf("expected input error, got %q", out.String())
	}
}
