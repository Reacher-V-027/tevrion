package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Reacher-V-027/tevrion/internal/mnemonic"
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
	case "restore":
		restoreKey()
	case "words":
		showWords()
	case "balance":
		balance()
	case "send":
		send()
	case "address":
		showAddress()
	default:
		usage()
	}
}

func usage() {
	fmt.Println("usage:")
	fmt.Println("  wallet new [--classic]")
	fmt.Println("  wallet restore [--classic]")
	fmt.Println("  wallet words")
	fmt.Println("  wallet address [--only]")
	fmt.Println("  wallet balance NODE_ADDRESS")
	fmt.Println("  wallet send NODE_ADDRESS TO_ADDRESS AMOUNT")
	fmt.Println("key file:", keyPath, "(change it with the TEVRION_KEY environment variable)")
	fmt.Println("new creates a quantum-resistant (type 2) address; --classic creates a normal (type 1) address")
	fmt.Println("restore rebuilds a wallet from its 24 recovery words (use --classic only if it was a type 1 wallet)")
	os.Exit(1)
}

// keyTypeFlag reads the optional --classic flag after the command name.
func keyTypeFlag(usageText string) bool {
	hybrid := true
	if len(os.Args) > 2 {
		if os.Args[2] != "--classic" || len(os.Args) > 3 {
			fail(usageText)
		}
		hybrid = false
	}
	return hybrid
}

func checkNoKeyFile() {
	if _, err := os.Stat(keyPath); err == nil {
		fail("a key file already exists:", keyPath)
	}
}

// saveKey encrypts the key with a new password and writes the key file.
func saveKey(k *walletKey) {
	if err := os.MkdirAll(filepath.Dir(keyPath), 0o700); err != nil {
		fail("cannot create the key folder:", err)
	}
	password := newPassword()
	text, err := encryptKey(k.raw(), password)
	if err != nil {
		fail("error:", err)
	}
	err = writeSynced(keyPath, text, os.O_WRONLY|os.O_CREATE|os.O_EXCL)
	if err != nil {
		os.Remove(keyPath)
		fail("cannot write the key file:", err)
	}
}

func printWords(k *walletKey) {
	list, err := mnemonic.Encode(k.entropy)
	if err != nil {
		fail("error:", err)
	}
	fmt.Println()
	fmt.Println("YOUR 24 RECOVERY WORDS (write them on paper, in this order):")
	for i, w := range list {
		fmt.Printf("%2d. %s\n", i+1, w)
	}
	fmt.Println()
	fmt.Println("These words rebuild this wallet on any device: wallet restore")
	if k.seed == nil {
		fmt.Println("This is a classic (type 1) wallet: restore it with: wallet restore --classic")
	}
	fmt.Println("Anyone who sees these words can take your coins. Never type them online or share them.")
	fmt.Println("If you lose both the password and the words, the coins are lost for good.")
}

func newKey() {
	hybrid := keyTypeFlag("usage: wallet new [--classic]")
	checkNoKeyFile()
	k, err := newWalletKey(hybrid)
	if err != nil {
		fail("error:", err)
	}
	saveKey(k)
	fmt.Println("Key created, encrypted and saved.")
	fmt.Println("Address type:", k.typeName())
	fmt.Println("Address:", k.address())
	printWords(k)
}

func restoreKey() {
	hybrid := keyTypeFlag("usage: wallet restore [--classic]")
	checkNoKeyFile()
	text := readPassword("Enter the 24 words separated by spaces (hidden): ")
	entropy, err := mnemonic.Decode(mnemonic.Split(text))
	if err != nil {
		fail("error:", err)
	}
	k, err := walletKeyFromEntropy(entropy, hybrid)
	if err != nil {
		fail("error:", err)
	}
	saveKey(k)
	fmt.Println("Wallet restored, encrypted and saved.")
	fmt.Println("Address type:", k.typeName())
	fmt.Println("Address:", k.address())
	fmt.Println("Check that this address is the one you expect.")
}

func showWords() {
	k := loadKey()
	printWords(k)
}

func showAddress() {
	k := loadKey()
	if len(os.Args) > 2 {
		if os.Args[2] != "--only" {
			fail("usage: wallet address [--only]")
		}
		fmt.Println(k.address())
		return
	}
	fmt.Println("Address type:", k.typeName())
	fmt.Println("Address:", k.address())
}
