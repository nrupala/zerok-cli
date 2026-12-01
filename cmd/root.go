// Copyright (c) 2026 Nrupal Akolkar
// SPDX-License-Identifier: MIT

package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	vaultPath string
	password  string
)

var rootCmd = &cobra.Command{
	Use:   "zerok-cli",
	Short: "Zerok Vault CLI - Zero-knowledge encrypted file management",
	Long: `Zerok Vault CLI - Command-line tool for managing encrypted vaults

Features:
- Mass import of files with encryption
- SHA-256 deduplication
- Integrity verification
- Vault management

Examples:
  zerok-cli init --path ./vault --password mysecret
  zerok-cli import --path ./vault --source ~/photos
  zerok-cli verify --path ./vault
  zerok-cli hash --source ./folder --move ./duplicates`,
}

// Execute runs the root command (and whichever subcommand the user
// selected), returning any error from command execution to main,
// which prints it and exits non-zero.
func Execute() error {
	return rootCmd.Execute()
}

// init registers the persistent --path and --password flags shared by
// all subcommands: --path selects the vault directory and --password
// supplies the vault password (prompted for when not provided).
func init() {
	rootCmd.PersistentFlags().StringVarP(&vaultPath, "path", "p", "./vault", "Path to vault directory")
	rootCmd.PersistentFlags().StringVarP(&password, "password", "w", "", "Vault password (prompted if not provided)")
}

// getVaultPath returns the configured vault path, falling back to a
// "vault" directory under the current working directory when the
// --path flag value is empty.
func getVaultPath() string {
	if vaultPath == "" {
		cwd, _ := os.Getwd()
		return cwd + "/vault"
	}
	return vaultPath
}

// getPassword returns the --password flag value when one was given;
// otherwise it prompts on stdout and reads one line from stdin.
func getPassword() string {
	if password != "" {
		return password
	}
	fmt.Print("Enter vault password: ")
	var pwd string
	fmt.Scanln(&pwd)
	return pwd
}

// ensureVaultDir creates the vault directory (including parents) when
// it does not already exist, and does nothing when it does.
func ensureVaultDir() error {
	path := getVaultPath()
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return os.MkdirAll(path, 0755)
	}
	return nil
}