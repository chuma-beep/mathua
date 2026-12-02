# The hypergeometric function

The hypergeometric function sums a ratio of rising factorials, and Gauss evaluated it at 1.

## Series

\({}_{2}F_{1}(a,b;c;z)=\sum_{n\ge0}\frac{(a)_{n}(b)_{n}}{(c)_{n}}\frac{z^{n}}{n!}\).

## Gauss value

At \(z=1\) the series equals \(\frac{\Gamma(c)\Gamma(c-a-b)}{\Gamma(c-a)\Gamma(c-b)}\) when the real parts allow it.

## Special cases

Many elementary functions are hypergeometric with one parameter suppressed, and the geometric series is \({}_{1}F_{0}(1;;z)\).

To check your understanding, read the parameters, apply the Gauss formula and reduce a parameter.

Hypergeometric series unify most of the classical special functions.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (hypergeometric series and its equation)

For $|z| < 1$,
$${}_2F_1(a,b;c;z) = \sum_{n\ge0}\frac{(a)_n(b)_n}{(c)_n\,n!}z^n, \qquad (a)_n = a(a+1)\cdots(a+n-1),$$
satisfies $z(1-z)F'' + [c - (a+b+1)z]F' - abF = 0$, and the radius of convergence is $1$ unless $a$ or $b$ is a non-positive integer, in which case the series is a polynomial.

## Proof

Let $F = \sum c_n z^n$ with $c_n = \frac{(a)_n(b)_n}{(c)_n n!}$. Then $c_{n+1}/c_n = \frac{(a+n)(b+n)}{(c+n)(n+1)} \to 1$, so the radius is $1$. Substituting into the equation and collecting the coefficient of $z^n$ gives
$$(n+1)(n+c)c_{n+1} - \big[n(n-1) + (a+b+1)n + ab\big]c_n,$$
and the bracket factors as $(n+a)(n+b)$, which is exactly the recursion determining $c_{n+1}$.

## Worked example

Evaluate ${}_2F_1(1,1;2;z)$ and identify it.

**Step 1.** $(1)_n = n!$, so the term is $\dfrac{n!\,n!}{(2)_n\,n!}z^n = \dfrac{n!}{(n+1)!}z^n = \dfrac{z^n}{n+1}$.

**Step 2.** The sum is $\sum_{n\ge0}\dfrac{z^n}{n+1} = -\dfrac{\ln(1-z)}{z}$.

**Step 3.** At $z = 1/2$: $-\ln(1/2)/(1/2) = 2\ln 2 \approx 1.3863$.

**Answer.** $-\dfrac{\ln(1-z)}{z}$, value $2\ln2$ at $z=1/2$.

**Check.** Partial sums: $1 + 0.25 + 0.0833 + 0.03125 = 1.3646$, approaching $1.3863$.

### Common mistake

Assuming convergence beyond $|z| = 1$. The ratio tends to $1$, so the radius is exactly $1$; analytic continuation is a separate construction, not a property of the series.
