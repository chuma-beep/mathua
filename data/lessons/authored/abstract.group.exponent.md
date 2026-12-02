# The exponent of a group

The exponent is the least positive integer killing every element. It is the least common multiple of the element orders.

## Definition

The exponent \(e\) satisfies \(g^e=1\) for every \(g\), and divides \(|G|\) by Lagrange's theorem.

## Examples

The cyclic group \(C_n\) has exponent \(n\), and \(S_n\) has exponent the least common multiple of \(1,\dots,n\).

## Dihedral case

\(D_n\) has exponent the least common multiple of 2 and \(n\).

To check your understanding, take the lcm, compute the cyclic case and combine rotations.

The exponent is the universal order of the group.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Exponent divides the group order)

For a finite group $G$, let $\exp(G)$ be the least $m$ with $g^m = e$ for all $g$. Then $\exp(G)$ divides $|G|$, and $\exp(G)$ is the least common multiple of the element orders.

## Proof

Each element order divides $|G|$ by Lagrange, so the least common multiple of the element orders divides $|G|$. That least common multiple satisfies $g^m = e$ for every $g$, so it is at least $\exp(G)$; conversely $\exp(G)$ is a common multiple of the element orders, hence at least their least common multiple. So the two agree and both divide $|G|$.

## Worked example

Compute the exponent of $S_3$ and of $D_4$.

**Step 1.** In $S_3$ the element orders are $1, 2, 3$, so the exponent is $6 = |S_3|$.

**Step 2.** In $D_4$ the orders are $1, 2, 4$, so the exponent is $4$, while $|D_4| = 8$.

**Step 3.** Both exponents divide the group order.

**Answer.** $\exp(S_3) = 6$ and $\exp(D_4) = 4$.

**Check.** The element $r$ of $D_4$ has order $4$, so the exponent is at least $4$, and every element satisfies $g^4 = e$, so it is exactly $4$.

### Counterexample

The exponent can be a proper divisor of the order, so it does not detect the group size. Every nonidentity element of $C_2 \times C_2$ has order $2$, giving exponent $2$ for a group of order $4$; the same exponent occurs for $C_2$ of order $2$. Exponent and order together give more information than either alone, which is why both appear in the classification of groups of small order.
