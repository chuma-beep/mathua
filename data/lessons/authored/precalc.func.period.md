# Periodic functions

A periodic function repeats its values at a fixed spacing called the period. The smallest positive spacing with that property is the fundamental period.

## Definition

A function is periodic with period p when f(x + p) = f(x) for every input x. Any multiple of a period is also a period.

## Fundamental period

The fundamental period is the smallest positive period. A graph that repeats every 4 units and also every 8 units has fundamental period 4.

## Scaled periods

For sin(bx) and cos(bx) the fundamental period is 2 pi divided by the absolute value of b, so a larger frequency shortens the period.

To check your understanding, state the repeat rule, find the smallest repeat and divide by the frequency.

Periodicity lets one cycle determine the whole graph.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (periods transfer through the inner scale)

If $f$ has period $P$, then $g(x)=f(kx)$ with $k\ne 0$ has period $P/|k|$. When $f$ has a least positive period, so does $g$, and it is exactly $P/|k|$.

## Proof

Compute $g(x+P/|k|)=f(kx+kP/|k|)=f(kx\pm P)=f(kx)=g(x)$, so $P/|k|$ is a period. If $0<T<P/|k|$ were a period of $g$, then $|k|T<P$ would be a period of $f$ by the same computation in reverse, contradicting minimality of $P$.

## Worked example

**Step 1.** Take $g(x)=\sin(2x)$ with $f=\sin$ of period $2\pi$.

**Step 2.** Apply the rule with $k=2$: the period is $2\pi/2=\pi$.

**Step 3.** Verify at two points: $g(0)=0$ and $g(\pi)=\sin 2\pi=0$.

**Step 4.** Check the midpoint does not repeat: $g(\pi/4)=\sin(\pi/2)=1$, so $\pi$ is the least period.

**Answer.** The period of $\sin(2x)$ is $\pi$.

**Check.** The argument increases by $2\pi$ exactly when $x$ increases by $\pi$.

### Common mistake

Reading the coefficient as the period. A coefficient $k=2$ doubles the frequency, so the period halves; it does not become $2$.
