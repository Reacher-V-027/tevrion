package mnemonic

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"strings"
)

// The standard BIP-39 English word list (2048 words).
//
//go:embed english.txt
var wordsFile string

const (
	// EntropyLen is the size of the secret number, in bytes.
	EntropyLen = 32
	// WordCount is the number of words that write the secret number.
	WordCount = 24

	wordListHash = "2f5eed53a4727b4bf8880d8f3f199efc90e58503646d9ff8eff3a2ed3b24dbda"
)

var (
	words []string
	index map[string]int
)

func init() {
	sum := sha256.Sum256([]byte(wordsFile))
	if hex.EncodeToString(sum[:]) != wordListHash {
		panic("mnemonic: the word list was changed")
	}
	words = strings.Fields(wordsFile)
	if len(words) != 2048 {
		panic("mnemonic: the word list must have 2048 words")
	}
	index = make(map[string]int, len(words))
	for i, w := range words {
		index[w] = i
	}
}

// Encode writes a 32-byte secret number as 24 words. The last word
// also carries a checksum.
func Encode(entropy []byte) ([]string, error) {
	if len(entropy) != EntropyLen {
		return nil, errors.New("mnemonic: the secret number must be 32 bytes")
	}
	sum := sha256.Sum256(entropy)
	data := make([]byte, 0, EntropyLen+1)
	data = append(data, entropy...)
	data = append(data, sum[0])
	out := make([]string, WordCount)
	for i := 0; i < WordCount; i++ {
		v := 0
		for b := 0; b < 11; b++ {
			pos := i*11 + b
			bit := (data[pos/8] >> (7 - uint(pos%8))) & 1
			v = v<<1 | int(bit)
		}
		out[i] = words[v]
	}
	return out, nil
}

// Decode turns 24 words back into the secret number. It refuses a
// wrong word count, an unknown word and a wrong checksum.
func Decode(list []string) ([]byte, error) {
	if len(list) != WordCount {
		return nil, errors.New("mnemonic: expected exactly 24 words")
	}
	data := make([]byte, EntropyLen+1)
	for i, w := range list {
		v, ok := index[w]
		if !ok {
			return nil, errors.New("mnemonic: a word is not in the list")
		}
		for b := 0; b < 11; b++ {
			bit := byte(v>>(10-uint(b))) & 1
			pos := i*11 + b
			data[pos/8] |= bit << (7 - uint(pos%8))
		}
	}
	sum := sha256.Sum256(data[:EntropyLen])
	if data[EntropyLen] != sum[0] {
		return nil, errors.New("mnemonic: wrong checksum, a word is wrong or out of order")
	}
	return append([]byte(nil), data[:EntropyLen]...), nil
}

// Split cleans typed text into a list of lowercase words.
func Split(text string) []string {
	return strings.Fields(strings.ToLower(text))
}
