# Parity of functions

An even function satisfies f(-x) = f(x) and an odd function satisfies f(-x) = -f(x). The first graph is symmetric about the y-axis and the second about the origin.

## Testing a rule

Substitute -x for x and simplify. If the result equals the original rule the function is even; if it is the negative of the original rule it is odd.

## Powers

A single power x^n is even when n is even and odd when n is odd. A sum of powers is even or odd only when every term has the same parity.

## Symmetry

Even and odd are symmetry statements, so a graph can be tested by reflecting it across the y-axis or rotating it by a half turn about the origin.

To check your understanding, substitute -x, check the exponent and reflect across the y-axis.

Most functions are neither even nor odd, and a sum of mixed parities is one of them.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (even and odd symmetry)

A function is even when $f(-x)=f(x)$ for every $x$ in its domain, odd when $f(-x)=-f(x)$, and its graph is symmetric about the $y$-axis in the first case and about the origin in the second.

## Proof

If $f(-x)=f(x)$, then for every point $(x,f(x))$ on the graph the point $(-x,f(x))$ also lies on it, which is the reflection across the $y$-axis. If $f(-x)=-f(x)$, then $(-x,-f(x))$ lies on the graph whenever $(x,f(x))$ does, and that is the half-turn about the origin. Conversely, either symmetry forces the corresponding identity by comparing the two points that must both be on the graph.

## Worked example

Classify $f(x)=x^4-3x^2$, $g(x)=x^3+x$ and $h(x)=x^2+x$.

**Step 1.** $f(-x) = x^4-3x^2 = f(x)$, so $f$ is even.

**Step 2.** $g(-x) = -x^3-x = -g(x)$, so $g$ is odd.

**Step 3.** $h(-x) = x^2-x$, which is neither $h(x)$ nor $-h(x)$, so $h$ is neither.

**Answer.** Even, odd, neither.

**Check.** Every term of $f$ has even degree and every term of $g$ has odd degree, which is exactly the rule for polynomials; $h$ mixes degrees, as required.

### Common mistake

Deciding on one test value. Checking $f(1)=f(-1)$ proves nothing about $x=2$; the identity must hold for every $x$ in the domain, which is why the algebraic substitution is the argument.
