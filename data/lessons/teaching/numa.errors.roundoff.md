# Floating-Point Roundoff and Machine Epsilon

**Machine epsilon:** the gap between one and the next representable floating-point number, the natural unit of the rounding error that every machine arithmetic carries.

## Finite storage, infinite numbers

A machine stores a number as a sign, a fixed-length significand and an exponent, so only finitely many reals are representable. Every other real is rounded to the nearest one, and the relative error of that rounding is at most about half of machine epsilon. The significand length sets epsilon, which is roughly ten to the minus sixteen for the usual double precision.

## Worked: a number that will not terminate

One tenth is a finite decimal but its binary expansion never stops, so it cannot be stored exactly. The stored value is the nearest double, and the difference is a rounding error of the order of machine epsilon times one tenth. Adding one tenth ten times does not give exactly one, which is a direct consequence of this rounding.

## Rounding is not associative

Each floating-point operation rounds its result, so regrouping a sum changes which roundings happen and can change the answer. Adding a tiny number to a large one can even lose the tiny number entirely, because it falls below the last digit of the large one. This is why the order of a computation is part of the algorithm, not an afterthought.

## Theorem (roundoff accumulates)

Each arithmetic operation introduces a relative error of at most $u=2^{-53}$, so a sum of $n$ terms computed in floating point has a forward error bounded by about $nu\sum|x_i|$; the bound grows linearly in the number of operations.

## Proof

Model each operation as exact followed by a perturbation of relative size at most $u$. Adding $n$ numbers, the partial sums each carry a rounded result, and the triangle inequality bounds the total by $u$ times the sum of the magnitudes processed so far; summing the arithmetic series gives the $nu$ factor.

## Worked example

Add $10^{7}$ copies of $10^{-7}$ in double precision.
**Step 1.** The exact sum is 1.
**Step 2.** The computed sum is $0.9999999999\ldots$ with error near $10^{-9}$ for sequential summation of a well-scaled list, and much worse if a large term is added first.
**Step 3.** Adding $10^{16}$ to 1 and then subtracting $10^{16}$ returns 0, not 1.

**Answer.** sequential error about $nu\cdot$ scale; the large-then-cancel case destroys the answer completely.

**Check.** Compensated (Kahan) summation of the same list returns 1 to full precision.

### Common mistake

Blaming the hardware for a wrong sum when the algorithm added a huge number before a small one.
