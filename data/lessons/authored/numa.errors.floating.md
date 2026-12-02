# Floating-point representation error

A computer stores numbers in a fixed number of binary digits. Most decimal fractions cannot be represented exactly in that format, so every stored value may already carry a small error before any arithmetic begins. Understanding that error is the first step in trusting a numerical result.

## Numbers a machine can hold

Floating-point numbers are written as a sign, a significand and an exponent. The significand has a fixed number of bits, so only finitely many values exist in any interval. The gap between neighbouring values is the machine epsilon at that scale.

A number such as 0.1 has no finite binary expansion, just as \(1/3\) has no finite decimal expansion. The stored value is the nearest representable number, and the difference is the representation error. It is small, but it is not zero.

## Absolute and relative error

Absolute error is the size of the difference: \(|\hat x-x|\). Relative error divides by the true value: \(|\hat x-x|/|x|\). Relative error is usually the more informative measure because it accounts for scale.

An absolute error of 0.01 is serious for a length of 0.05 and negligible for a length of 1000. The relative error says which case you are in. Percent error is relative error multiplied by one hundred.

## Significant digits

The number of correct significant digits is roughly the negative logarithm of the relative error. A relative error of \(10^{-3}\) leaves about three correct digits. Rounding to a stated number of significant figures keeps the leading digits and replaces the rest with zeros.

Significant figures count from the first nonzero digit, not from the decimal point. Trailing zeros after the decimal point are significant; leading zeros are not. Reporting more digits than the error justifies suggests a precision the computation does not have.

## Theorem (the floating-point grid)

IEEE double numbers have the form $\pm m\cdot2^{e}$ with a 53-bit significand, so within each binade $[2^{e},2^{e+1})$ consecutive numbers are spaced by $2^{e-52}$; the relative spacing is at most $2^{-52}=2.22\times10^{-16}$.

## Proof

Writing a number in binary normalised form fixes its leading bit at 1, leaving 52 explicit fractional bits; consecutive representable values therefore differ by one unit in the last place, which is $2^{e-52}$ for a number of size $2^{e}$. Dividing by the number gives a relative gap between $2^{-53}$ and $2^{-52}$.

## Worked example

Find the gap at 1 and at 1000.
**Step 1.** At $1=2^{0}$ the gap is $2^{-52}=2.2204\times10^{-16}$.
**Step 2.** At $1000$, between $2^{9}=512$ and $2^{10}=1024$, the gap is $2^{9-52}=2^{-43}=1.1369\times10^{-13}$.
**Step 3.** The relative gaps are $2.22\times10^{-16}$ and $1.14\times10^{-16}$, both about $u$.

**Answer.** gaps $2.22\times10^{-16}$ near 1 and $1.14\times10^{-13}$ near 1000.

**Check.** $1000+10^{-13}$ is representable distinctly from 1000, while $1+10^{-17}$ is not.

### Common mistake

Assuming the absolute spacing is uniform across the real line; it doubles at every power of two.
