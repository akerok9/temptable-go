package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func run(args []string, out io.Writer, errOut io.Writer) int {
	fs := flag.NewFlagSet("temptable", flag.ContinueOnError)
	fs.SetOutput(errOut)
	from := fs.Int("from", 0, "first Celsius value")
	to := fs.Int("to", 100, "last Celsius value")
	step := fs.Int("step", 10, "increment between rows")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	rows, err := BuildRows(*from, *to, *step)
	if err != nil {
		fmt.Fprintf(errOut, "temptable: %v\n", err)
		return 2
	}
	if err := WriteTable(out, rows); err != nil {
		fmt.Fprintf(errOut, "temptable: %v\n", err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
