# Rational exponents

A rational exponent combines a power and a root. The denominator of the exponent is the root, and the numerator is the power, so \(a^{m/n}\) means the \(n\)-th root of \(a\), raised to the \(m\)-th power.

## A root and a power

The definition is

\[
a^{m/n}=\left(\sqrt[n]{a}\right)^m=\sqrt[n]{a^m}.
\]

Both orders give the same value when the root exists. Taking the root first usually keeps the numbers smaller, which is why it is the preferred order in arithmetic.

The base must be non-negative when the root is even. A negative base with an even denominator has no real value, and that case is outside this concept.

## Evaluate the root first

Write the base as a perfect power. If \(a=k^n\), then

\[
a^{m/n}=\left(k^n\right)^{m/n}=k^m.
\]

For example, \(8=2^3\), so \(8^{2/3}=(2^3)^{2/3}=2^2=4\). Recognizing the perfect power is the whole computation; the exponent rule only moves the factors.

## Negative exponents take a reciprocal

A negative exponent means

\[
a^{-m/n}=\frac{1}{a^{m/n}}.
\]

Evaluate the positive power first, then take the reciprocal. The sign of the exponent does not affect the root or the power, only the final flip.

The result can be an integer or a fraction. A fraction is entered in the form \(1/4\), not as a decimal approximation, because the value is exact.

## Theorem (rational exponents)

For $a>0$ and integers $m,n$ with $n>0$, $a^{m/n}=\bigl(\sqrt[n]{a}\bigr)^m=\sqrt[n]{a^m}$, and $a^{-m/n}=1/a^{m/n}$.

## Proof

Set $a^{1/n}$ to be the positive $n$-th root of $a$; then $(a^{1/n})^n=a$, so the power laws for integer exponents extend to this definition and $(a^{1/n})^m=a^{m/n}$. The negative exponent rule follows from $a^{m/n}a^{-m/n}=a^0=1$.

## Worked example

Evaluate $8^{2/3}$ and $16^{-3/4}$.

**Step 1.** $\sqrt[3]{8}=2$, so $8^{2/3}=2^2=4$.

**Step 2.** $\sqrt[4]{16}=2$, so $16^{3/4}=8$.

**Step 3.** The negative exponent reciprocates: $16^{-3/4}=1/8$.

**Answer.** $4$ and $0.125$.

**Check.** $4^{3/2}=(\sqrt4)^3=8$, consistent with $8^{2/3}\cdot8^{1/3}=8$.

### Common mistake

Reading $8^{2/3}$ as $\sqrt[3]{8^2}$ is correct, but $8^{2/3}=8^{2}/8^{3}$ is not: the exponent is a single fraction, not a subtraction.
