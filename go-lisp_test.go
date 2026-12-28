package main

import (
	"testing"

	"github.com/janne/go-lisp/lisp"
)

func TestReplResult(t *testing.T) {
	for _, test := range []struct {
		expr, want string
	}{
		{"(quote ())", ";Value: ()"},
		{"(cdr (quote (2)))", ";Value: ()"},
		{"(cons 1 (quote ()))", ";Value: (1)"},
		{"(if false 42)", ";Unspecified return value"},
		{"(display 7)", ";Unspecified return value"},
	} {
		result, err := lisp.EvalString(test.expr)
		if err != nil {
			t.Fatal(err)
		}
		if got := replResult(result); got != test.want {
			t.Errorf("%s: got %q, want %q", test.expr, got, test.want)
		}
	}
}
