package sig

import "testing"

func TestSignVerify(t *testing.T) {
	priv, err := NewKey()
	if err != nil {
		t.Fatal(err)
	}
	pub := PublicKeyBytes(priv)
	msg := []byte("send 5 TEVR")
	s := Sign(priv, msg)

	if !Verify(pub, msg, s) {
		t.Fatal("valid signature rejected")
	}
	if Verify(pub, []byte("send 500 TEVR"), s) {
		t.Fatal("tampered data accepted")
	}
	other, err := NewKey()
	if err != nil {
		t.Fatal(err)
	}
	if Verify(PublicKeyBytes(other), msg, s) {
		t.Fatal("wrong key accepted")
	}
}
