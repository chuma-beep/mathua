package exact

import (
	"errors"
	"math/big"
	"strings"
	"testing"
)

// The contract the exact mode promises: equal values in any accepted form,
// and no tolerance. A shorter decimal of a repeating fraction must fail.
func TestEqualContract(t *testing.T) {
	accept := []struct{ expected, answer string }{
		{"1/2", "2/4"},
		{"1/2", "0.5"},
		{"3/5", "0.6"},
		{"-2/3", "-4/6"},
		{"2", "2"},
		{"2", "2.0"},
		{"0.125", "1/8"},
		{".5", "1/2"},
		{"-0.5", "-1/2"},
		{"+1/2", "0.50"},
		{"1", "1."},
	}
	for _, c := range accept {
		ok, err := Equal(c.expected, c.answer)
		if err != nil {
			t.Fatalf("Equal(%q, %q): %v", c.expected, c.answer, err)
		}
		if !ok {
			t.Fatalf("Equal(%q, %q) = false, want true", c.expected, c.answer)
		}
	}

	reject := []struct{ expected, answer string }{
		{"1/3", "0.333"},
		{"1/3", "0.3333333333"},
		{"1/2", "0.5000001"},
		{"2", "3"},
		{"-2/3", "2/3"},
	}
	for _, c := range reject {
		ok, err := Equal(c.expected, c.answer)
		if err != nil {
			t.Fatalf("Equal(%q, %q): %v", c.expected, c.answer, err)
		}
		if ok {
			t.Fatalf("Equal(%q, %q) = true, want false", c.expected, c.answer)
		}
	}
}

func TestParseRejectsMalformed(t *testing.T) {
	cases := []string{
		"", "   ", "1/", "/2", "1/0", "1//2", "1.2.3", "1e3", "1,000",
		"x", "1=1", "1+1", "1 2", "--1", "1-", "abc/2",
	}
	for _, in := range cases {
		if _, err := Parse(in); err == nil {
			t.Fatalf("Parse(%q) succeeded, want an error", in)
		}
	}
	if _, err := Parse(strings.Repeat("9", MaxInputLength+1)); !errors.Is(err, ErrTooLong) {
		t.Fatalf("long input should report ErrTooLong, got %v", err)
	}
	huge := "1/" + strings.Repeat("9", 170)
	if _, err := Parse(huge); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("oversized denominator should report ErrTooLarge, got %v", err)
	}
}

func TestFormatIsCanonical(t *testing.T) {
	cases := []struct {
		r    *big.Rat
		want string
	}{
		{big.NewRat(1, 2), "1/2"},
		{big.NewRat(4, 2), "2"},
		{big.NewRat(-4, 6), "-2/3"},
		{big.NewRat(1, 8), "1/8"},
		{big.NewRat(0, 5), "0"},
	}
	for _, c := range cases {
		if got := Format(c.r); got != c.want {
			t.Fatalf("Format(%v) = %q, want %q", c.r, got, c.want)
		}
	}
}

// Every value written in canonical form must parse back to itself, so a
// displayed answer can be fed to the same comparison the learner meets.
func TestFormatRoundTrip(t *testing.T) {
	for num := int64(-20); num <= 20; num++ {
		for den := int64(1); den <= 12; den++ {
			r := big.NewRat(num, den)
			back, err := Parse(Format(r))
			if err != nil {
				t.Fatalf("Parse(Format(%s)): %v", Format(r), err)
			}
			if back.Cmp(r) != 0 {
				t.Fatalf("%s round-tripped to %s", Format(r), Format(back))
			}
		}
	}
}

func TestEqualRejectsMalformedAnswer(t *testing.T) {
	if _, err := Equal("1/2", "half"); err == nil {
		t.Fatal("a malformed answer should surface an error, not a miss")
	}
	if _, err := Equal("half", "1/2"); err == nil {
		t.Fatal("a malformed expected value should surface an error")
	}
}
