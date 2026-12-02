# Local extrema

A local maximum is a value at least as large as every nearby value, and a local minimum is a value at most as large as every nearby value. They are the peaks and valleys of a graph.

## Local and absolute

A local extremum compares with nearby points only. An absolute extremum compares with the whole domain.

## Turning points

At a smooth turning point the graph changes direction, so a local extremum sits where the curve stops rising and starts falling, or the reverse.

## Counting extrema

A polynomial of degree n has at most n - 1 turning points, so it has at most n - 1 local extrema.

To check your understanding, compare nearby values, find where direction changes and use the degree.

A local extremum is a value of the function, while the input where it occurs is the location.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (location of extrema)

If $f$ has a local extremum at an interior point where differences near that point change sign, the sign of $f(x)-f(c)$ changes at $c$; for a polynomial this happens only where the factor $x-c$ has odd multiplicity.

## Proof

A local maximum at $c$ means $f(x)-f(c) \le 0$ for all $x$ near $c$, and a local minimum means $f(x)-f(c) \ge 0$. Write $f(x)-f(c) = (x-c)^{k}q(x)$ with $q(c) \ne 0$. For $x$ close to $c$, $q(x)$ keeps the sign of $q(c)$, so the sign of the difference is the sign of $q(c)$ times the sign of $(x-c)^k$. When $k$ is even that sign is the same on both sides, and when $k$ is odd it flips; the difference can keep one sign on both sides only in the even case, which is the stated criterion.

## Worked example

Find the local extrema of $f(x)=x^3-3x$.

**Step 1.** Factor the difference about a candidate $c$: $f(x)-f(c) = (x-c)(x^2+xc+c^2-3)$.

**Step 2.** At $c=-1$ the second factor is $x^2-x-2 = (x-2)(x+1)$, so $f(x)-f(-1) = (x+1)^2(x-2)$, which is non-positive near $-1$ because $(x+1)^2 \ge 0$ and $x-2<0$. Local maximum, value $f(-1) = 2$.

**Step 3.** At $c=1$ the second factor is $x^2+x-2 = (x+2)(x-1)$, so $f(x)-f(1) = (x-1)^2(x+2)$, non-negative near $1$. Local minimum, value $f(1) = -2$.

**Answer.** Local maximum $2$ at $x=-1$; local minimum $-2$ at $x=1$.

**Check.** For $x$ large positive the cubic is large positive, and for $x$ large negative it is large negative, so a rise then fall then rise is the only possible shape, matching one maximum and one minimum.

### Common mistake

Calling every place where the graph flattens an extremum. A factor of even multiplicity, such as $(x-2)^2$ in $(x-2)^3$, makes the graph flatten without turning around.
