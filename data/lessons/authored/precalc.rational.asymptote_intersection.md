# Intersections with an oblique asymptote

A rational function can cross its oblique asymptote. The crossing points are the finite solutions of a polynomial equation.

## The oblique asymptote

Divide the numerator by the denominator to find the linear part. That line is the oblique asymptote. The remainder controls the approach at infinity.

## Solving the intersection

Set the rational function equal to the asymptote line. Multiply by the denominator and simplify. The resulting equation has degree equal to the remainder degree.

## When intersections are absent

If the simplified equation has no real solution, the graph never crosses the asymptote. A positive constant remainder keeps the graph on one side. The asymptotic approach is still present.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (a horizontal asymptote can be crossed)

Let $f=p/q$ with $\deg p=\deg q=n$ and leading coefficients $a_n,b_n$. Then $y=L=a_n/b_n$ is the horizontal asymptote, and the graph meets that line exactly at the real solutions of $p(x)-Lq(x)=0$, a polynomial equation of degree at most $n-1$.

## Proof

Dividing numerator and denominator by $x^n$ gives $f(x)\to a_n/b_n$ as $|x|\to\infty$, so $y=L$ is the asymptote. Meeting the line means $p(x)/q(x)=L$, that is $p(x)-Lq(x)=0$ where $q\ne 0$. The leading terms cancel, so the degree drops to at most $n-1$, and such an equation can have real roots.

## Worked example

**Step 1.** Take $f(x)=\dfrac{x^2+x}{x^2+1}$.

**Step 2.** Read the asymptote: equal degrees, leading coefficients $1$ and $1$, so $y=1$.

**Step 3.** Solve $x^2+x=x^2+1$.

**Step 4.** Simplify: $x=1$.

**Step 5.** Evaluate at the crossing: $f(1)=2/2=1$.

**Answer.** The graph crosses its horizontal asymptote at $(1,1)$.

**Check.** At $x=10$ the value is $110/101\approx1.089>1$, and at $x=-10$ it is $90/101\approx0.891<1$, so the graph does pass through the line.

### Common mistake

Believing the graph never touches a horizontal asymptote. That is true for a strictly positive remainder such as $1/x^2$, but when the remainder changes sign the curve crosses.
