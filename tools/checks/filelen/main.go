package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	root := flag.String("root", ".", "repository root to scan")
	allow := flag.String("allow", "tools/checks/filelen/allowlist.txt", "allowlist file")
	quiet := flag.Bool("quiet", false, "print nothing when clean")
	flag.Parse()

	violations, err := Check(*root, *allow)
	if err != nil {
		fmt.Fprintln(os.Stderr, "filelen:", err)
		os.Exit(2)
	}
	if len(violations) > 0 {
		for _, v := range violations {
			fmt.Fprintf(os.Stderr, "FILELEN FAIL %s: %d lines (max %d)\n", v.Path, v.Lines, v.Max)
		}
		os.Exit(1)
	}
	if !*quiet {
		fmt.Println("filelen: OK — every code file is within the line limit")
	}
}
