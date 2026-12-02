# Holes in Rational Graphs

**Hole:** A point where a rational function is undefined because a factor cancelled, but the surrounding values approach a finite limit. The graph has a missing point there rather than an asymptote.

## A cancelled factor is a hole

If the numerator and denominator share the factor $(x-a)$, the function is undefined at $a$, but after cancelling, the simplified function is defined there. The original graph is the simplified graph with the point at $x = a$ removed.

## Worked: (x^2 - 4)/(x - 2)

1. Factor the numerator: $x^2 - 4 = (x-2)(x+2)$.
2. Cancel $x-2$: the simplified function is $x+2$, defined everywhere.
3. The original is undefined at $x = 2$, so the graph is the line $y = x+2$ with a hole at $(2,4)$.

## Holes versus asymptotes

A hole comes from a factor that cancels; a vertical asymptote comes from a factor that remains in the denominator. After cancelling, check which factors are left: the cancelled ones give holes, the surviving ones give asymptotes. A factor that appears more often in the denominator than the numerator still leaves an asymptote after partial cancellation.

## Theorem (a cancelled factor is a hole, not an asymptote)

If $f(x)=p(x)/q(x)$ and $(x-c)$ divides both $p$ and $q$, then after cancelling, the reduced function $g$ agrees with $f$ everywhere except at $c$, and the graph of $f$ has a hole at $\left(c,\lim_{x\to c}g(x)\right)$ provided the limit exists.

## Proof

Write $p=(x-c)\tilde p$ and $q=(x-c)\tilde q$. For $x\ne c$ the factors cancel and $f(x)=\tilde p(x)/\tilde q(x)=g(x)$. At $x=c$ the original expression is $0/0$, hence undefined, while $g(c)$ is a finite number when $\tilde q(c)\ne 0$. So the graph misses exactly one point of the reduced curve.

## Worked example

**Step 1.** Take $f(x)=\dfrac{x^2-9}{x-3}$.

**Step 2.** Factor the numerator: $(x-3)(x+3)$.

**Step 3.** Cancel for $x\ne 3$: $f(x)=x+3$.

**Step 4.** Evaluate the limit at $3$: $3+3=6$.

**Answer.** The graph is the line $y=x+3$ with a hole at $(3,6)$.

**Check.** $f(2.9)=5.9$ and $f(3.1)=6.1$, approaching $6$ from both sides.

### Common mistake

Calling $x=3$ a vertical asymptote. The factor cancels, so the function stays bounded; only an uncancelled factor in the denominator produces a vertical asymptote.
