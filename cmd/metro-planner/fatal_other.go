//go:build !windows

package main

import (
	"fmt"
	"os"
)

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "metro-planner : %v\n", err)
	os.Exit(1)
}
