package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	root := flag.String("root", ".", "repository root")
	quiet := flag.Bool("quiet", false, "print nothing when versions are in sync")
	flag.Parse()

	mismatches, version, err := Check(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "versionsync:", err)
		os.Exit(2)
	}
	if len(mismatches) > 0 {
		for _, m := range mismatches {
			fmt.Fprintf(os.Stderr, "VERSION MISMATCH %s: got %q, want %q\n", m.Target, m.Got, m.Want)
		}
		os.Exit(1)
	}
	if !*quiet {
		fmt.Printf("versionsync: OK — all targets at %s\n", version)
	}
}
