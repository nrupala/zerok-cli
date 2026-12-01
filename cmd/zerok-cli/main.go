// Copyright (c) 2026 Nrupal Akolkar
// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"os"

	"github.com/zerok-vault/zerok-cli/cmd"
)

// main runs the CLI through cmd.Execute and, on error, prints the
// error to stderr and exits with status 1.
func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}