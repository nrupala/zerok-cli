// Copyright (c) 2026 Nrupal Akolkar
// SPDX-License-Identifier: MIT

package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zerok-vault/zerok-cli/pkg/crypto"
	"github.com/zerok-vault/zerok-cli/pkg/storage"
)

// buildTestVault creates a vault directory in the same layout cmd/init
// produces: salt.bin, verifier.bin, and a data/ store holding one
// encrypted file under the given password.
func buildTestVault(t *testing.T, password string) string {
	t.Helper()

	vault := t.TempDir()

	salt, err := crypto.GenerateSalt()
	if err != nil {
		t.Fatalf("GenerateSalt: %v", err)
	}
	key := crypto.DeriveKey(password, salt)

	verifier, err := crypto.CreateVerifier(key)
	if err != nil {
		t.Fatalf("CreateVerifier: %v", err)
	}

	if err := os.MkdirAll(filepath.Join(vault, "data"), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(vault, "salt.bin"), salt, 0600); err != nil {
		t.Fatalf("WriteFile salt: %v", err)
	}
	if err := os.WriteFile(filepath.Join(vault, "verifier.bin"), verifier, 0600); err != nil {
		t.Fatalf("WriteFile verifier: %v", err)
	}

	store, err := storage.NewFileStore(filepath.Join(vault, "data"), key)
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	src := filepath.Join(vault, "note.txt")
	if err := os.WriteFile(src, []byte("vault contents under test"), 0600); err != nil {
		t.Fatalf("WriteFile source: %v", err)
	}
	if _, err := store.EncryptAndSave(src); err != nil {
		t.Fatalf("EncryptAndSave: %v", err)
	}
	os.Remove(src)

	return vault
}

// TestRunVerifyCorrectPassword proves the verify path passes integrity
// with the password the vault was created with.
func TestRunVerifyCorrectPassword(t *testing.T) {
	vault := buildTestVault(t, "correct-password")
	if err := runVerify(vault, "correct-password", true); err != nil {
		t.Fatalf("runVerify with correct password: %v", err)
	}
}

// TestRunVerifyWrongPasswordFails proves the verify path no longer
// silently passes with a wrong password: the password is authenticated
// against the stored verifier and the store is keyed, so verification
// must return an error. (Regression test for the discarded-password
// defect in cmd/verify.go, fixed 2026-12-01.)
func TestRunVerifyWrongPasswordFails(t *testing.T) {
	vault := buildTestVault(t, "correct-password")
	if err := runVerify(vault, "wrong-password", true); err == nil {
		t.Fatal("runVerify with wrong password succeeded, want error")
	}
}
