// Package exact parses and compares exact rational answers.
//
// The numeric grader tolerates approximations: an expected decimal accepts
// half a unit in its last printed place, and an expected fraction accepts a
// decimal within a flat window. That is right for measurements and wrong for a
// probability or a posterior parameter, where 0.333 is not one third.
//
// This package is deliberately narrow. It reads one rational value written as
// an integer, a fraction or a terminating decimal, and it compares values
// exactly. It does not parse algebraic numbers, variables, functions or
// expressions, and it is not a symbolic engine. Anything that needs a tolerance
// stays on the numeric grader.
package exact

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
)

// Limits keep a hostile answer from allocating without bound. They are far
// above any answer a generator publishes.
const (
	MaxInputLength = 200
	MaxBitLen      = 512
)

var (
	// ErrSyntax reports input outside the phase-one grammar.
	ErrSyntax = errors.New("exact: not an integer, fraction or terminating decimal")
	// ErrDivZero reports a zero denominator.
	ErrDivZero = errors.New("exact: division by zero")
	// ErrTooLong reports input over MaxInputLength.
	ErrTooLong = fmt.Errorf("exact: answer is longer than %d characters", MaxInputLength)
	// ErrTooLarge reports a numerator or denominator over MaxBitLen bits.
	ErrTooLarge = fmt.Errorf("exact: numerator or denominator exceeds %d bits", MaxBitLen)
)

// Parse reads a rational value.
//
// Accepted forms: "7", "-7", "+7", "1/3", "-2/4", "0.5", "-0.125", ".5", "2.".
// Rejected forms: empty input, "1/0", "1e-3", "2/3/4", "x", "1 1/2", "3,5",
// "1/3 + 0", anything with a comparison or an equals sign, and any input over
// the length or bit limits.
//
// The result is always in lowest terms, so 2/4 and 0.5 parse to the same value.
func Parse(input string) (*big.Rat, error) {
	if len(input) > MaxInputLength {
		return nil, ErrTooLong
	}
	s := strings.TrimSpace(input)
	if s == "" {
		return nil, ErrSyntax
	}

	negative := false
	switch s[0] {
	case '+':
		s = s[1:]
	case '-':
		negative = true
		s = s[1:]
	}
	if s == "" {
		return nil, ErrSyntax
	}

	value, err := parseUnsigned(s)
	if err != nil {
		return nil, err
	}
	if negative {
		value.Neg(value)
	}
	if value.Num().BitLen() > MaxBitLen || value.Denom().BitLen() > MaxBitLen {
		return nil, ErrTooLarge
	}
	return value, nil
}

func parseUnsigned(s string) (*big.Rat, error) {
	if slash := strings.IndexByte(s, '/'); slash >= 0 {
		if strings.IndexByte(s[slash+1:], '/') >= 0 {
			return nil, ErrSyntax
		}
		num, ok := parseDigits(s[:slash])
		if !ok {
			return nil, ErrSyntax
		}
		den, ok := parseDigits(s[slash+1:])
		if !ok {
			return nil, ErrSyntax
		}
		if den.Sign() == 0 {
			return nil, ErrDivZero
		}
		return new(big.Rat).SetFrac(num, den), nil
	}

	dot := strings.IndexByte(s, '.')
	if dot < 0 {
		num, ok := parseDigits(s)
		if !ok {
			return nil, ErrSyntax
		}
		return new(big.Rat).SetInt(num), nil
	}
	if strings.IndexByte(s[dot+1:], '.') >= 0 {
		return nil, ErrSyntax
	}
	whole := s[:dot]
	frac := s[dot+1:]
	if whole == "" && frac == "" {
		return nil, ErrSyntax
	}
	digits := whole + frac
	num, ok := parseDigits(digits)
	if !ok {
		return nil, ErrSyntax
	}
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(len(frac))), nil)
	return new(big.Rat).SetFrac(num, scale), nil
}

// parseDigits accepts a non-empty run of ASCII digits and nothing else.
func parseDigits(s string) (*big.Int, bool) {
	if s == "" {
		return nil, false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return nil, false
		}
	}
	n, ok := new(big.Int).SetString(s, 10)
	if !ok {
		return nil, false
	}
	return n, true
}

// Format writes a rational in lowest terms: an integer when the denominator is
// one, otherwise "a/b". It is the canonical form used in explanations, so two
// equal answers always render the same way.
func Format(r *big.Rat) string {
	if r == nil {
		return ""
	}
	if r.IsInt() {
		return r.Num().String()
	}
	return r.Num().String() + "/" + r.Denom().String()
}

// Equal reports whether two written answers denote the same rational value.
// It returns the first parse error so the caller can distinguish an invalid
// learner answer from a mismatch.
func Equal(expected, answer string) (bool, error) {
	want, err := Parse(expected)
	if err != nil {
		return false, fmt.Errorf("expected: %w", err)
	}
	got, err := Parse(answer)
	if err != nil {
		return false, err
	}
	return want.Cmp(got) == 0, nil
}
