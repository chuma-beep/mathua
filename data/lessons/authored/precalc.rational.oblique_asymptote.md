# Oblique asymptotes

## When the degree is one higher

A rational function whose numerator's degree exceeds its denominator's by exactly one has an oblique asymptote: the graph approaches a slanted line rather than a horizontal one. If the difference is larger there is no asymptote at all, only higher-degree growth.

The distinction matters because the end behaviour of the function is then linear rather than constant.

## Finding the slope

Dividing the numerator by the denominator gives a quotient plus a proper remainder. The remainder becomes negligible for large \(x\), so the quotient is the asymptote, and its leading coefficient is the slope.

For \((2x^2 + 3x + 1)/(x + 4)\), the quotient is \(2x - 5\) with a remainder, so the asymptote is \(y = 2x - 5\) and the slope is 2.

## The polynomial division behind it

The division is the same long division that finds a remainder, and the identity \(f(x) = q(x) + r(x)/d(x)\) is what makes the asymptotic statement precise. As \(x\) grows, the fraction \(r(x)/d(x)\) tends to zero because the remainder has lower degree than the divisor, so the function and its quotient differ by less and less.

That identity also explains the horizontal case: when the degree difference is zero, the quotient is a constant and the asymptote is horizontal.

## Theorem (a slant asymptote is the polynomial part of the division)

Let $f=p/q$ with $\deg p=\deg q+1$. Divide $p$ by $q$ to get $p(x)=q(x)s(x)+r(x)$ with $\deg r<\deg q$ and $\deg s=1$. Then $f(x)=s(x)+r(x)/q(x)$, the line $y=s(x)$ is the slant asymptote, and the signed gap is $r(x)/q(x)\to 0$.

## Proof

The division algorithm gives the identity. Dividing by $q$ yields $f=s+r/q$, and since $\deg r<\deg q$, the quotient $r/q$ tends to $0$ as $|x|\to\infty$. Hence the graph approaches the line $y=s(x)$, which is not horizontal because $\deg s=1$.

## Worked example

**Step 1.** Take $f(x)=\dfrac{2x^2-3x+1}{x-2}$.

**Step 2.** Divide: $2x^2-3x+1=(x-2)(2x+1)+3$.

**Step 3.** Rewrite: $f(x)=2x+1+\dfrac{3}{x-2}$.

**Step 4.** Read the asymptote: $y=2x+1$.

**Step 5.** Check one value: $f(4)=2(4)+1+3/2=10.5$, and the line gives $9$.

**Answer.** The slant asymptote is $y=2x+1$, approached from above for $x>2$.

**Check.** The gap $3/(x-2)\to 0$, as the theorem requires.

### Common mistake

Taking the asymptote to be the ratio of leading coefficients. That rule applies only when the degrees are equal; with a degree difference of one, the asymptote is the quotient line, not a constant.
