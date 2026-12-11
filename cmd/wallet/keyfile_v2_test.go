package main

import (
	"strings"
	"testing"
)

func TestKeyFileHeaderV2(t *testing.T) {
	text, err := encryptKey([]byte{1, 2, 3}, "a good test password")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(text, "TEVRION-KEY-V2\n") {
		t.Fatal("key file must start with the V2 header")
	}
	old := strings.Replace(text, "TEVRION-KEY-V2", "TEVRION-KEY-V1", 1)
	if _, err := decryptKey(old, "a good test password"); err == nil {
		t.Fatal("an old V1 file must be refused")
	}
}
