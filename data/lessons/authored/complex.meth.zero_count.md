# Counting zeros

The argument principle counts zeros minus poles as the change in argument divided by 2π.

## Principle

For a meromorphic function, the winding of its image equals the number of zeros minus the number of poles inside the contour.

## Polynomials

A polynomial has no poles, so the count reduces to its zeros, and outside the roots the count is zero.

## Entire functions

An entire function with no zeros gives a zero count for every contour, as \(e^{z}\) does.

To check your understanding, count zeros, use the degree and test for zeros.

The argument principle converts an analytic count into a geometric winding.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (counting zeros by an integral)

Let $f$ be analytic on and inside a simple closed curve $\gamma$, with no zeros on $\gamma$. Then the number of zeros of $f$ inside $\gamma$, counted with multiplicity, is
$$Z = \frac{1}{2\pi i}\oint_\gamma \frac{f'(z)}{f(z)}\,dz .$$

## Proof

Let $a_1,\dots,a_r$ be the distinct zeros inside, of orders $m_1,\dots,m_r$. Near $a_k$ write $f(z) = (z-a_k)^{m_k}g_k(z)$ with $g_k$ analytic and nonzero, so
$$\frac{f'(z)}{f(z)} = \frac{m_k}{z-a_k} + \frac{g_k'(z)}{g_k(z)},$$
where the second term is analytic near $a_k$. Hence $f'/f$ has simple poles at the $a_k$ with residues $m_k$ and no other singularities inside $\gamma$. The residue theorem gives $Z = \sum_k m_k$.

## Worked example

Count the zeros of $f(z) = z^4 - 1$ in $|z| < \tfrac32$.

**Step 1.** The zeros are the fourth roots of unity: $1, -1, i, -i$, each simple.

**Step 2.** All have modulus $1 < 1.5$, so all four lie inside.

**Step 3.** $Z = 4$.

**Answer.** $4$.

**Check.** Rouché with $z^4$ against $-1$: on $|z| = 1.5$ we have $|-1| = 1 < |z|^4 = 5.0625$, so $z^4-1$ has as many zeros inside as $z^4$, namely four.

### Common mistake

Counting distinct zeros instead of multiplicities. For $f(z) = (z-1)^2(z+2)$ inside a large circle the answer is $3$: the double zero at $1$ contributes twice, which is exactly what the residue $m_k = 2$ records.
