// Copyright (c) 2026 Nrupal Akolkar
// SPDX-License-Identifier: MIT

package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/zerok-vault/zerok-cli/pkg/crypto"
	"github.com/zerok-vault/zerok-cli/pkg/storage"
	"github.com/spf13/cobra"
)

// runVerify authenticates the password against the vault and checks the
// integrity of every stored file. The key is derived from the supplied
// password and the stored salt, the password is checked against the
// stored verifier, and the store is built with the derived key — so a
// wrong password fails here instead of being silently ignored.
// (Fixed 2026-12-01: the password and salt were previously loaded and
// discarded, and the store was built with a nil key.)
func runVerify(path string, pwd string, quiet bool) error {
	salt, err := os.ReadFile(path + "/salt.bin")
	if err != nil {
		return fmt.Errorf("vault not found")
	}

	key := crypto.DeriveKey(pwd, salt)

	// Authenticate the password against the stored verifier, if present.
	if verifier, err := os.ReadFile(path + "/verifier.bin"); err == nil {
		if !crypto.VerifyPassword(pwd, salt, verifier) {
			return fmt.Errorf("invalid password")
		}
	}

	store, err := storage.NewFileStore(path+"/data", key)
	if err != nil {
		return err
	}

	// List all files
	files, err := store.ListFiles()
	if err != nil {
		return err
	}

	fmt.Printf("Verifying %d files...\n", len(files))

	verified := 0
	corrupted := 0

	for _, fileID := range files {
		_, err := store.VerifyIntegrity(fileID)
		if err != nil {
			corrupted++
			fmt.Printf("  [CORRUPTED] %s\n", fileID)
		} else {
			verified++
			if !quiet {
				fmt.Printf("  [OK] %s\n", fileID)
			}
		}
	}

	fmt.Printf("\nIntegrity check complete:\n")
	fmt.Printf("  Verified:   %d\n", verified)
	fmt.Printf("  Corrupted:  %d\n", corrupted)

	if corrupted > 0 {
		return fmt.Errorf("%d file(s) failed integrity verification", corrupted)
	}

	return nil
}

var verifyCmd = &cobra.Command{
	Use:   "verify",
	Short: "Verify vault integrity",
	Long:  `Checks integrity of all encrypted files in the vault`,
	RunE: func(cmd *cobra.Command, args []string) error {
		pwd := getPassword()
		if pwd == "" {
			return fmt.Errorf("password required")
		}

		return runVerify(getVaultPath(), pwd, quiet)
	},
}

var quiet bool

// init registers the verify command on the root command and defines
// its --quiet flag (only show errors).
func init() {
	rootCmd.AddCommand(verifyCmd)
	verifyCmd.Flags().BoolVarP(&quiet, "quiet", "q", false, "Only show errors")
}

var hashCmd = &cobra.Command{
	Use:   "hash",
	Short: "Find duplicate files",
	Long:  `Uses SHA-256 to find and display duplicate files`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if sourcePath == "" {
			return fmt.Errorf("source path required (--source)")
		}

		// Get all files from source directory
		var files []string

		entries, err := os.ReadDir(sourcePath)
		if err != nil {
			return err
		}

		for _, e := range entries {
			if !e.IsDir() {
				files = append(files, sourcePath+"/"+e.Name())
			}
		}

		duplicates, err := storage.HashFiles(files)
		if err != nil {
			return err
		}

		if len(duplicates) == 0 {
			fmt.Println("No duplicates found")
			return nil
		}

		fmt.Printf("Found %d duplicate groups:\n\n", len(duplicates))

		totalWasted := int64(0)

		for hash, paths := range duplicates {
			fmt.Printf("Hash: %s\n", hash[:16])
			fmt.Printf("  Files (%d):\n", len(paths))
			
			for _, p := range paths {
				info, _ := os.Stat(p)
				fmt.Printf("    - %s (%.2f MB)\n", p, float64(info.Size())/(1024*1024))
				totalWasted += info.Size()
			}
			fmt.Println()
		}

		fmt.Printf("Total wasted space: %.2f MB\n", float64(totalWasted)/(1024*1024))

		if dedupeMove != "" {
			// Move every duplicate except the first file of each group
			// into the target directory.
			// (Fixed 2026-12-01: this previously only printed
			// "Deduplication requested..." and moved nothing.)
			if err := os.MkdirAll(dedupeMove, 0755); err != nil {
				return fmt.Errorf("cannot create move directory: %w", err)
			}

			moved := 0
			for _, paths := range duplicates {
				for _, p := range paths[1:] {
					dest := filepath.Join(dedupeMove, filepath.Base(p))
					if _, err := os.Stat(dest); err == nil {
						return fmt.Errorf("refusing to overwrite existing file: %s", dest)
					}
					if err := os.Rename(p, dest); err != nil {
						// Cross-device fallback: copy then remove.
						if err := storage.CopyFile(p, dest); err != nil {
							return fmt.Errorf("failed to move %s: %w", p, err)
						}
						if err := os.Remove(p); err != nil {
							return fmt.Errorf("failed to remove original %s: %w", p, err)
						}
					}
					fmt.Printf("  Moved duplicate: %s -> %s\n", p, dest)
					moved++
				}
			}
			fmt.Printf("\nMoved %d duplicate file(s) to %s\n", moved, dedupeMove)
		}

		return nil
	},
}

var dedupeMove string

// init registers the hash command on the root command and defines its
// --source and --move flags.
func init() {
	rootCmd.AddCommand(hashCmd)
	hashCmd.Flags().StringVarP(&sourcePath, "source", "s", "", "Source directory to scan")
	hashCmd.Flags().StringVarP(&dedupeMove, "move", "m", "", "Move duplicates to specified directory")
}