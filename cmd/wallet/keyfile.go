package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/term"
)

const keyFileHeader = "TEVRION-KEY-V1"

const (
	kdfTime    = 3
	kdfMemory  = 64 * 1024 // KiB, so 64 MiB
	kdfThreads = 4
	const keyFileHeader = "TEVRION-KEY-V2"
)

func deriveKey(password, salt []byte) []byte {
	return argon2.IDKey(password, salt, kdfTime, kdfMemory, kdfThreads, 32)
}

// encryptKey returns the text stored in an encrypted key file.
func encryptKey(raw []byte, password string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	aead, err := chacha20poly1305.New(deriveKey([]byte(password), salt))
	if err != nil {
		return "", err
	}
	nonce := make([]byte, chacha20poly1305.NonceSize)
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := aead.Seal(nil, nonce, raw, []byte(keyFileHeader))
	blob := make([]byte, 0, saltLen+len(nonce)+len(sealed))
	blob = append(blob, salt...)
	blob = append(blob, nonce...)
	blob = append(blob, sealed...)
	return keyFileHeader + "\n" + hex.EncodeToString(blob) + "\n", nil
}

// decryptKey opens the text of an encrypted key file.
func decryptKey(text, password string) ([]byte, error) {
	parts := strings.Fields(text)
	if len(parts) != 2 || parts[0] != keyFileHeader {
		return nil, errors.New("not an encrypted key file")
	}
	blob, err := hex.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("key file is damaged")
	}
	if len(blob) < saltLen+chacha20poly1305.NonceSize+chacha20poly1305.Overhead {
		return nil, errors.New("key file is damaged")
	}
	salt := blob[:saltLen]
	nonce := blob[saltLen : saltLen+chacha20poly1305.NonceSize]
	sealed := blob[saltLen+chacha20poly1305.NonceSize:]
	aead, err := chacha20poly1305.New(deriveKey([]byte(password), salt))
	if err != nil {
		return nil, err
	}
	raw, err := aead.Open(nil, nonce, sealed, []byte(keyFileHeader))
	if err != nil {
		return nil, errors.New("wrong password or damaged key file")
	}
	return raw, nil
}

func readPassword(prompt string) string {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		fail("a password needs an interactive terminal")
	}
	fmt.Fprint(os.Stderr, prompt)
	pw, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		fail("cannot read the password:", err)
	}
	return string(pw)
}

func newPassword() string {
	p1 := readPassword("New password (at least 12 characters): ")
	if len(p1) < 12 {
		fail("the password is too short")
	}
	p2 := readPassword("Repeat the password: ")
	if p1 != p2 {
		fail("the passwords do not match")
	}
	return p1
}

func writeSynced(path, text string, flags int) error {
	f, err := os.OpenFile(path, flags, 0o600)
	if err != nil {
		return err
	}
	_, err = f.WriteString(text)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}
