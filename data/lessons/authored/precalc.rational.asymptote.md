# Asymptotes of a rational function

## Vertical asymptotes

A rational function has a vertical asymptote where its denominator vanishes and its numerator does not. Solving the denominator for zero gives the location, and the graph rises or falls without bound on each side of it.

For \(f(x) = (3x + 1)/(2x - 8)\) the denominator vanishes at \(x = 4\), so that is the vertical asymptote. If the numerator vanished there too, the common factor would cancel and the graph would have a hole instead of an asymptote.

## Horizontal asymptotes

The end behaviour is decided by the degrees. A denominator of higher degree gives the horizontal asymptote \(y = 0\); equal degrees give the ratio of the leading coefficients; a numerator of higher degree gives no horizontal asymptote, though there may be an oblique one.

For \((2x^2 + 5)/(4x^2 - 1)\) the degrees are equal, so the horizontal asymptote is \(y = 2/4 = 1/2\).

## Sketching

The two kinds of asymptote, the intercepts, and the sign of the function between the vertical asymptotes are enough to sketch the shape without plotting many points. The signs are what say which way each branch leaves.

A graph that crosses its horizontal asymptote is possible and common, because the asymptote describes the end behaviour only, not a barrier the curve cannot cross.

## Theorem (vertical and horizontal asymptotes)

Let $r(x) = p(x)/q(x)$ with $q \neq 0$ near $c$. If $q(c)=0$ and $p(c) \neq 0$, then $x=c$ is a vertical asymptote. For large $|x|$, if $\deg p < \deg q$ the horizontal asymptote is $y=0$; if the degrees are equal it is $y = a_n/b_n$; if $\deg p > \deg q$ there is no horizontal asymptote, though a polynomial asymptote may exist when the excess is one.

## Proof

Near $c$ with $p(c)\neq 0$ and $q(c)=0$, the quotient behaves like $p(c)/q(x)$ and $|q(x)|\to 0$, so $|r(x)|\to\infty$. At infinity, divide numerator and denominator by $x^{\deg q}$: every term with a negative power of $x$ tends to $0$, leaving $0$ when $\deg p<\deg q$ and $a_n/b_n$ when the degrees are equal. When $\deg p>\deg q$ the leading quotient grows without bound.

## Worked example

**Step 1.** $r(x) = \dfrac{2x^2 - 3x + 1}{x^2 - 4}$.

**Step 2.** Denominator zeros: $x = 2$ and $x = -2$. Numerator at those points: $8 - 6 + 1 = 3 \neq 0$ and $8 + 6 + 1 = 15 \neq 0$, so both are vertical asymptotes.

**Step 3.** Degrees are equal ($2$ and $2$), so the horizontal asymptote is $y = 2/1 = 2$.

**Answer.** Vertical asymptotes $x = \pm2$, horizontal asymptote $y = 2$.

**Check.** At $x = 100$ the value is $\dfrac{20000 - 300 + 1}{10000 - 4} \approx \dfrac{19701}{9996} \approx 1.971$, close to $2$; at $x = 2.01$ the value is about $\dfrac{3.06}{0.0401}\approx 76$, growing without bound.

### Common mistake

Declaring a vertical asymptote at a zero of the denominator that also cancels with the numerator. That is a hole, not an asymptote, and it disappears once the common factor is removed.
