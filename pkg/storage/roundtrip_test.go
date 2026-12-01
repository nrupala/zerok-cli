// Copyright (c) 2026 Nrupal Akolkar
// SPDX-License-Identifier: MIT

package storage

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/zerok-vault/zerok-cli/pkg/crypto"
)

// TestEncryptAndSaveDecryptAndReadRoundTrip proves a file stored through
// EncryptAndSave can be read back byte-identically through
// DecryptAndRead. This is the regression test for the discarded-nonce
// defect in crypto.EncryptFile (fixed 2026-12-01): before the fix,
// DecryptAndRead treated the first 12 bytes of ciphertext as the nonce
// and decryption could never succeed.
func TestEncryptAndSaveDecryptAndReadRoundTrip(t *testing.T) {
	salt, err := crypto.GenerateSalt()
	if err != nil {
		t.Fatalf("GenerateSalt: %v", err)
	}
	key := crypto.DeriveKey("round-trip-password", salt)

	dir := t.TempDir()
	store, err := NewFileStore(filepath.Join(dir, "data"), key)
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}

	plaintext := []byte("zerok storage round-trip payload \x00\x01\x02 binary-safe")
	src := filepath.Join(dir, "payload.bin")
	if err := os.WriteFile(src, plaintext, 0600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	info, err := store.EncryptAndSave(src)
	if err != nil {
		t.Fatalf("EncryptAndSave: %v", err)
	}

	// The stored bytes must not be the plaintext.
	stored, err := os.ReadFile(filepath.Join(dir, "data", info.ID+".enc"))
	if err != nil {
		t.Fatalf("ReadFile stored: %v", err)
	}
	if bytes.Equal(stored, plaintext) {
		t.Fatal("stored file equals plaintext")
	}
	if len(stored) <= crypto.NonceBytes {
		t.Fatalf("stored file too short for nonce+ciphertext layout: %d bytes", len(stored))
	}

	got, err := store.DecryptAndRead(info.ID)
	if err != nil {
		t.Fatalf("DecryptAndRead: %v", err)
	}
	if !bytes.Equal(got, plaintext) {
		t.Fatalf("round-trip mismatch: got %q, want %q", got, plaintext)
	}

	// A store built with the wrong key must not read the file back.
	wrongKey := crypto.DeriveKey("wrong-password", salt)
	wrongStore, err := NewFileStore(filepath.Join(dir, "data"), wrongKey)
	if err != nil {
		t.Fatalf("NewFileStore (wrong key): %v", err)
	}
	if _, err := wrongStore.DecryptAndRead(info.ID); err == nil {
		t.Fatal("DecryptAndRead with wrong key succeeded, want error")
	}
}

// TestEncryptFileDecryptFileRoundTrip proves the crypto-level file
// helpers round-trip: EncryptFile output is nonce||ciphertext, and
// DecryptFile with the extracted nonce recovers the original bytes.
func TestEncryptFileDecryptFileRoundTrip(t *testing.T) {
	salt, err := crypto.GenerateSalt()
	if err != nil {
		t.Fatalf("GenerateSalt: %v", err)
	}
	key := crypto.DeriveKey("file-password", salt)

	plaintext := []byte("encrypt-file round-trip payload")
	encrypted, err := crypto.EncryptFile(key, plaintext)
	if err != nil {
		t.Fatalf("EncryptFile: %v", err)
	}
	if bytes.Equal(encrypted, plaintext) {
		t.Fatal("EncryptFile output equals plaintext")
	}
	if len(encrypted) <= crypto.NonceBytes {
		t.Fatalf("EncryptFile output too short for nonce+ciphertext layout: %d bytes", len(encrypted))
	}

	nonce := encrypted[:crypto.NonceBytes]
	ciphertext := encrypted[crypto.NonceBytes:]
	got, err := crypto.DecryptFile(key, nonce, ciphertext)
	if err != nil {
		t.Fatalf("DecryptFile: %v", err)
	}
	if !bytes.Equal(got, plaintext) {
		t.Fatalf("round-trip mismatch: got %q, want %q", got, plaintext)
	}
}
