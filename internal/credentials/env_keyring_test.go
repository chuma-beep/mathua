package credentials

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"testing"
)

func TestNewEnvKeyringSupportsVersionedRotationAndHex(t *testing.T) {
	k1 := bytes.Repeat([]byte{0x11}, 32)
	k2 := bytes.Repeat([]byte{0x22}, 32)
	spec := "1:" + base64.StdEncoding.EncodeToString(k1) + ", v2:" + hex.EncodeToString(k2)

	ring, err := NewEnvKeyring(spec, 2)
	if err != nil {
		t.Fatalf("NewEnvKeyring: %v", err)
	}
	cur, err := ring.Current(context.Background())
	if err != nil || cur != 2 {
		t.Fatalf("Current = %d, err=%v", cur, err)
	}
	got1, err := ring.Key(context.Background(), 1)
	if err != nil || !bytes.Equal(got1, k1) {
		t.Fatalf("Key(1) mismatch: err=%v", err)
	}
	got2, err := ring.Key(context.Background(), 2)
	if err != nil || !bytes.Equal(got2, k2) {
		t.Fatalf("Key(2) mismatch: err=%v", err)
	}
}

func TestNewEnvKeyringAcceptsSingleBareKey(t *testing.T) {
	k := bytes.Repeat([]byte{0xab}, 32)
	ring, err := NewEnvKeyring(base64.RawURLEncoding.EncodeToString(k), 1)
	if err != nil {
		t.Fatalf("NewEnvKeyring bare key: %v", err)
	}
	got, err := ring.Key(context.Background(), 1)
	if err != nil || !bytes.Equal(got, k) {
		t.Fatalf("Key(1) mismatch: err=%v", err)
	}
}

func TestNewEnvKeyringRejectsInvalidInputs(t *testing.T) {
	good := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x33}, 32))
	cases := []struct {
		name    string
		raw     string
		current int
	}{
		{"empty", "", 1},
		{"bad current", "1:" + good, 0},
		{"missing current", "1:" + good, 2},
		{"duplicate version", "1:" + good + ",1:" + good, 1},
		{"short key", "1:c2hvcnQ=", 1},
		{"multi without prefix", good + "," + good, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewEnvKeyring(tc.raw, tc.current)
			if !errors.Is(err, ErrKey) {
				t.Fatalf("err = %v, want ErrKey", err)
			}
		})
	}
}
