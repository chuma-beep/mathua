# Products of roots

The product of the roots is (-1)^n times the constant term divided by the leading coefficient.

## Quadratic

For \(az^{2}+bz+c\) the product of the roots is \(c/a\).

## Cubic

For \(az^{3}+bz^{2}+cz+d\) the product is \(-d/a\), because three roots contribute three sign changes.

## Roots of unity

The product of the \(n\)-th roots of unity is \((-1)^{n+1}\), read from the constant term of \(z^{n}-1\).

To check your understanding, read the constant term, apply the cubic sign and use the constant term.

The sign in the product formula alternates with the degree.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Vieta: product of roots)

With the same notation,
$$\prod_{k=1}^{n} r_k = (-1)^n \frac{a_0}{a_n}.$$

## Proof

In $p(z) = a_n\prod_k(z-r_k)$ set $z = 0$. The left side is $a_0$ and the right side is $a_n\prod_k(-r_k) = a_n(-1)^n\prod_k r_k$. Dividing by $a_n(-1)^n$ gives the formula.

## Worked example

For $p(z) = z^3 - 6z^2 + 11z - 6$, find the product of the roots.

**Step 1.** $a_0 = -6$, $a_3 = 1$, $n = 3$.

**Step 2.** $\prod r_k = (-1)^3(-6)/1 = 6$.

**Step 3.** The roots are $1, 2, 3$ (since $p(1) = 0$ and $p(z) = (z-1)(z-2)(z-3)$), and $1\cdot2\cdot3 = 6$.

**Answer.** $6$.

**Check.** Expanding $(z-1)(z-2)(z-3) = z^3 - 6z^2 + 11z - 6$ reproduces $p$ exactly.

### Common mistake

Losing the sign. For a cubic with $a_0 > 0$ the product is negative; forgetting $(-1)^n$ gives the wrong sign for every odd degree.
