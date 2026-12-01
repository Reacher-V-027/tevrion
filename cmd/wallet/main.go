package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"

	"github.com/Reacher-V-027/tevrion/internal/chain"
	"github.com/Reacher-V-027/tevrion/internal/sig"
)

// defaultKeyPath is ~/.tevrion/wallet.key (the folder is created when needed).
func defaultKeyPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "wallet.key"
	}
	return filepath.Join(home, ".tevrion", "wallet.key")
}

// keyPath is the key file. Set TEVRION_KEY to use another file.
var keyPath = func() string {
	if p := os.Getenv("TEVRION_KEY"); p != "" {
		return p
	}
	return defaultKeyPath()
}()

func fail(args ...any) {
	fmt.Fprintln(os.Stderr, args...)
	os.Exit(1)
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "new":
		newKey()
	case "balance":
		balance()
	case "send":
		send()
	case "address":
		showAddress()
	case "protect":
		protectKey()
	default:
		usage()
	}
}

func usage() {
	fmt.Println("usage:")
	fmt.Println("  wallet new")
	fmt.Println("  wallet protect")
	fmt.Println("  wallet address")
	fmt.Println("  wallet balance NODE_ADDRESS")
	fmt.Println("  wallet send NODE_ADDRESS TO_ADDRESS AMOUNT")
	fmt.Println("key file:", keyPath, "(change it with the TEVRION_KEY environment variable)")
	os.Exit(1)
}

func addressOf(priv *secp256k1.PrivateKey) string {
	return chain.AddressFromPubKey(sig.PublicKeyBytes(priv))
}

func newKey() {
	if _, err := os.Stat(keyPath); err == nil {
		fail("a key file already exists:", keyPath)
	}
	if err := os.MkdirAll(filepath.Dir(keyPath), 0o700); err != nil {
		fail("cannot create the key folder:", err)
	}
	priv, err := sig.NewKey()
	if err != nil {
		fail("error:", err)
	}
	password := newPassword()
	text, err := encryptKey(priv.Serialize(), password)
	if err != nil {
		fail("error:", err)
	}
	err = writeSynced(keyPath, text, os.O_WRONLY|os.O_CREATE|os.O_EXCL)
	if err != nil {
		os.Remove(keyPath)
		fail("cannot write the key file:", err)
	}
	fmt.Println("Key created, encrypted and saved.")
	fmt.Println("Address:", addressOf(priv))
	fmt.Println("Back up the key file now. Never share it.")
	fmt.Println("If you lose the password, the coins are lost for good.")
}

// protectKey encrypts an existing plain key file in place.
func protectKey() {
	data, err := os.ReadFile(keyPath)
	if err != nil {
		fail("no key file:", err)
	}
	text := strings.TrimSpace(string(data))
	if strings.HasPrefix(text, keyFileHeader) {
		fail("the key file is already encrypted")
	}
	raw, err := hex.DecodeString(text)
	if err != nil || len(raw) != 32 {
		fail("key file is not valid")
	}
	password := newPassword()
	enc, err := encryptKey(raw, password)
	if err != nil {
		fail("error:", err)
	}
	back, err := decryptKey(enc, password)
	if err != nil || !bytes.Equal(back, raw) {
		fail("self-check failed, nothing was changed")
	}
	tmp := keyPath + ".new"
	err = writeSynced(tmp, enc, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
	if err != nil {
		os.Remove(tmp)
		fail("cannot write the new key file:", err)
	}
	if err := os.Rename(tmp, keyPath); err != nil {
		os.Remove(tmp)
		fail("cannot replace the key file:", err)
	}
	fmt.Println("Key file encrypted.")
	fmt.Println("Address:", addressOf(secp256k1.PrivKeyFromBytes(raw)))
	fmt.Println("If you lose the password, the coins are lost for good.")
}

func showAddress() {
	fmt.Println("Address:", addressOf(loadKey()))
}
