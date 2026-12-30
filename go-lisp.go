package main

import (
	"bufio"
	"flag"
	"fmt"
	"github.com/janne/go-lisp/lisp"
	"io"
	"io/ioutil"
	"os"
	"strings"
)

func main() {
	var file = flag.String("file", "", "File to interpret")
	var repl = flag.Bool("i", false, "Interactive mode")
	flag.Parse()

	if *repl {
		Repl()
	} else if *file != "" {
		if output, err := ioutil.ReadFile(*file); err != nil {
			fmt.Printf("ERROR: %v\n", err)
		} else {
			if _, err := lisp.EvalString(string(output)); err != nil {
				fmt.Printf("ERROR: %v\n", err)
			}
		}
	} else {
		if output, err := ioutil.ReadAll(bufio.NewReader(os.Stdin)); err != nil {
			fmt.Printf("ERROR: %v\n", err)
		} else {
			lisp.EvalString(string(output))
		}
	}
}

func Repl() {
	repl(os.Stdin, os.Stdout)
}

func repl(in io.Reader, out io.Writer) {
	fmt.Fprintln(out, "Welcome to the Lisp REPL")
	reader := bufio.NewReader(in)
	expr := ""
	for {
		if expr == "" {
			fmt.Fprintf(out, "\n> ")
		}
		line, readErr := reader.ReadString('\n')
		if readErr != nil && readErr != io.EOF {
			fmt.Fprintf(out, "ERROR: %v\n", readErr)
			return
		}
		if readErr == io.EOF && line == "" {
			return
		}
		expr = fmt.Sprintf("%v%v", expr, line)
		openCount := strings.Count(expr, "(")
		closeCount := strings.Count(expr, ")")
		if openCount < closeCount {
			fmt.Fprintf(out, "ERROR: Malformed expression: %v", line)
			expr = ""
		} else if openCount == closeCount {
			if strings.TrimSpace(expr) != "" {
				if response, err := lisp.EvalString(expr); err != nil {
					fmt.Fprintf(out, "ERROR: %v\n", err)
				} else {
					if response == lisp.Nil {
						fmt.Fprintln(out, ";Unspecified return value")
					} else {
						fmt.Fprintf(out, ";Value: %v\n", response.Inspect())
					}
				}
			}
			expr = ""
		}
		if readErr == io.EOF {
			return
		}
	}
}
