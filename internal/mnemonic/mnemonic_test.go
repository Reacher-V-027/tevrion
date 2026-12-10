package mnemonic

import (
	"bytes"
	"crypto/rand"
	"strings"
	"testing"
)

func TestWordListSize(t *testing.T) {
	if len(words) != 2048 {
		t.Fatalf("word list has %d words", len(words))
	}
}

func TestZeroVector(t *testing.T) {
	got, err := Encode(make([]byte, EntropyLen))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Repeat("abandon ", 23) + "art"
	if strings.Join(got, " ") != want {
		t.Fatalf("wrong words: %s", strings.Join(got, " "))
	}
}

func TestOnesVector(t *testing.T) {
	entropy := bytes.Repeat([]byte{0xff}, EntropyLen)
	got, err := Encode(entropy)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Repeat("zoo ", 23) + "vote"
	if strings.Join(got, " ") != want {
		t.Fatalf("wrong words: %s", strings.Join(got, " "))
	}
}

func TestRoundTrip(t *testing.T) {
	for i := 0; i < 500; i++ {
		entropy := make([]byte, EntropyLen)
		if _, err := rand.Read(entropy); err != nil {
			t.Fatal(err)
		}
		list, err := Encode(entropy)
		if err != nil {
			t.Fatal(err)
		}
		back, err := Decode(list)
		if err != nil || !bytes.Equal(back, entropy) {
			t.Fatal("round trip failed")
		}
	}
}

func TestWrongChecksumRefused(t *testing.T) {
	list := Split(strings.Repeat("abandon ", 24))
	if _, err := Decode(list); err == nil {
		t.Fatal("a wrong checksum was accepted")
	}
}

func TestUnknownWordAndWrongCount(t *testing.T) {
	list := Split(strings.Repeat("abandon ", 23) + "art")
	if _, err := Decode(list); err != nil {
		t.Fatal("the valid words were refused")
	}
	list[3] = "tevrion"
	if _, err := Decode(list); err == nil {
		t.Fatal("an unknown word was accepted")
	}
	if _, err := Decode(list[:23]); err == nil {
		t.Fatal("a short list was accepted")
	}
}

func TestSplitCleansText(t *testing.T) {
	got := Split("  Abandon\n ABANDON\tart ")
	if len(got) != 3 || got[0] != "abandon" || got[1] != "abandon" || got[2] != "art" {
		t.Fatalf("wrong split: %v", got)
	}
}
