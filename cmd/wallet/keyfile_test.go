package main

import (
	"bytes"
	"testing"
)

func TestKeyFileRoundTrip(t *testing.T) {
	raw := bytes.Repeat([]byte{7}, 32)
	text, err := encryptKey(raw, "correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	got, err := decryptKey(text, "correct horse battery")
	if err != nil || !bytes.Equal(got, raw) {
		t.Fatal("round trip failed")
	}
	if _, err := decryptKey(text, "wrong password here"); err == nil {
		t.Fatal("a wrong password must fail")
	}
}
