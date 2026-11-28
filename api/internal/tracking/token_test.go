package tracking

import "testing"

func TestSignVerify(t *testing.T) {
	secret := []byte("s3cret")
	c := Claims{Campaign: "c1", Recipient: "e-aiko", Kind: KindClick}
	tok := Sign(secret, c)
	got, err := Verify(secret, tok)
	if err != nil || got != c {
		t.Fatalf("verify = %+v, %v", got, err)
	}
	if _, err := Verify([]byte("other"), tok); err == nil {
		t.Fatal("wrong secret must fail")
	}
	if _, err := Verify(secret, tok+"x"); err == nil {
		t.Fatal("tampered token must fail")
	}
}
