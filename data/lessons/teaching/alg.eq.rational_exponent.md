# Equations with Rational Exponents

## Rational Powers

An equation with a rational exponent has the unknown inside a power such as x^(m/n). The exponent means the nth root of the mth power, so the equation can be rewritten with a radical. Solving usually means isolating the power and then raising both sides to the reciprocal n/m. For example, x^(2/3) = 4 is solved by raising both sides to the 3/2 power, giving x = 4^(3/2) = 8.

## Solving by Raising

The parity of the denominator controls the domain. An even denominator means an even root, which is only defined for nonnegative radicands when the result is real. An odd denominator allows negative radicands. Raising both sides to an even power can introduce solutions that do not satisfy the original equation, so every candidate must be checked. Raising to an odd power is reversible and does not create that particular problem.

## Checking Solutions

When the exponent is negative, first rewrite the expression as a reciprocal, then solve the positive-exponent equation. When the equation has two terms with rational powers, substituting a new variable for the root can reduce it to a quadratic. The final answer should list only the values that survive the check and should state the solution set explicitly, because an equation with an even root may have no real solution at all.

## Theorem (equations with rational exponents)

To solve $x^{m/n}=k$ with $n$ even, raise both sides to the $n/m$ power and check every candidate, because the even root admits only nonnegative results; with $n$ odd there is a single real solution $x=k^{n/m}$.

## Proof

Raising to the power $n/m$ inverts the map $x\mapsto x^{m/n}$ on the appropriate domain. For even $n$ that map is defined on $x\ge0$ and the equation $x^{m/n}=k$ requires $k\ge0$; negative candidates produced by the algebra lie outside the domain. For odd $n$ the map is a bijection of the reals, so no candidate is lost or added.

## Worked example

Solve $x^{2/3}=9$.

**Step 1.** Raise both sides to the $3/2$ power: $x=9^{3/2}$.

**Step 2.** $9^{3/2}=(\sqrt9)^3=27$.

**Step 3.** In fact $x^{2/3}=9$ also holds at $x=-27$, since $(-27)^{2/3}=9$; both signs survive because the exponent's denominator is odd.

**Answer.** $x=27$ or $x=-27$.

**Check.** $27^{2/3}=9$ and $(-27)^{2/3}=((-3)^3)^{2/3}=9$.

### Common mistake

Discarding the negative solution when the denominator of the exponent is odd, or keeping it when the denominator is even and the radicand is negative.
