# nth Roots and Radical Notation

## The Meaning of a Root

The nth root of a number a is a value whose nth power is a. In symbols, the nth root of a is written with a radical sign and an index n. When the index is two it is usually omitted and called the square root. The number under the sign is the radicand. Evaluating a root means finding the base that produces the radicand when raised to the index, so the cube root of 27 is 3 because 3^3 = 27.

## Roots and Exponents

Radicals and rational exponents are two notations for the same operation. The nth root of a is a^(1/n), and the nth root of a^m is a^(m/n). The denominator of the exponent is the index and the numerator is the power. This conversion is useful because exponent rules then apply: multiplying powers with the same base adds exponents, and raising a power to a power multiplies them. Simplifying a radical often means pulling out perfect nth powers.

## Domain and Sign

An even root of a negative number is not a real number, because no real number raised to an even power is negative. An odd root of a negative number is negative, since a negative base raised to an odd power stays negative. The domain of a radical expression therefore depends on the index and on whether the radicand can be negative. These sign rules are the usual source of errors when solving radical equations, where a computed value must be checked in the original equation.

## Theorem (even and odd roots)

For even $n$, $\sqrt[n]{a}$ is defined as a real number only for $a\ge0$, and $\sqrt[n]{a^n}=|a|$. For odd $n$ it is defined for every real $a$, and $\sqrt[n]{a^n}=a$.

## Proof

An even power is nonnegative, so no real $x$ has $x^n=a<0$; for $a\ge0$ the nonnegative root exists by completeness. For odd $n$ the map $x\mapsto x^n$ is strictly increasing and onto $\mathbb R$, so it has an inverse. Since $x^n=(-x)^n$ for even $n$, the root returns the nonnegative representative, hence $|a|$.

## Worked example

Evaluate $\sqrt[3]{-8}$, $\sqrt[4]{16}$ and $\sqrt[4]{-16}$.

**Step 1.** $(-2)^3=-8$, so $\sqrt[3]{-8}=-2$.

**Step 2.** $2^4=16$, so $\sqrt[4]{16}=2$; note $\sqrt[4]{(-2)^4}=|-2|=2$.

**Step 3.** $\sqrt[4]{-16}$ has no real value, since a fourth power is never negative.

**Answer.** $-2$, $2$ and undefined over the reals.

**Check.** $(-2)^3=-8$ and $2^4=16$ confirm the first two; no real fourth power is negative.

### Common mistake

Writing $\sqrt{x^2}=x$. It equals $|x|$: at $x=-3$ the root is $3$, not $-3$.
