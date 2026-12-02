# Continuing the zeta function

The zeta function is defined by a series only to the right of one. Analytic continuation extends it to the whole plane except a simple pole at one.

## Beyond the series

The series diverges for real parts at most one, but the function has a meromorphic continuation. Its only pole is simple, at s equal to one, with residue one.

## Values at negative integers

The continued function takes rational values at negative integers. Bernoulli numbers supply those values, and their denominators grow with the index.

## Trivial zeros

The continued function vanishes at every negative even integer. These trivial zeros are forced by the gamma factor, not by arithmetic.

To check your understanding, name the pole, use a Bernoulli number and locate a trivial zero.

Continuation is what makes the zeta function a global object, and the negative integers are where its values become visibly rational.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (meromorphic continuation with a pole of residue one)

$\zeta$ has a meromorphic continuation to $\mathbb C$ with a single simple pole at $s=1$ of residue $1$, and $\zeta(0)=-\tfrac12$, $\zeta(-1)=-\tfrac1{12}$.

## Proof

For $\Re s>0$ the alternating series $\eta(s)=\sum(-1)^{n-1}n^{-s}$ converges, and grouping terms gives $\eta(s)=(1-2^{1-s})\zeta(s)$. Since $1-2^{1-s}$ has a simple zero at $s=0$ and a simple zero at $s=1$ with $s=1$ also a pole of $\zeta$, the quotient extends: $\zeta(s)=\eta(s)/(1-2^{1-s})$ is meromorphic, with the pole at $s=1$ coming from $\eta(1)=\log2\neq0$. Iterating the same device against the functional equation extends $\zeta$ everywhere.

### Common mistake

Claiming the series $\sum n^{-s}$ converges at $s=0$: the continuation is a different object from the series, and $\zeta(0)=-\tfrac12$ says nothing about convergence.

## Worked example

**Step 1.** Use $\zeta(s)=\eta(s)/(1-2^{1-s})$ with $\eta(s)=\sum(-1)^{n-1}n^{-s}$.

**Step 2.** At $s=0$: $\eta(0)=1-1+1-1+\cdots$, whose Abel sum is $\tfrac12$.

**Step 3.** The denominator is $1-2^{1-0}=1-2=-1$.

**Answer.** $\zeta(0)=\tfrac12/(-1)=-\tfrac12$.

**Check.** The functional equation at $s=1$ reads $\zeta(1)=\infty$ on both sides, and at $s=-1$ the same device with $\eta(-1)=1-2+3-4+\cdots=\tfrac14$ gives $\zeta(-1)=\tfrac14/(1-4)=-\tfrac1{12}$, matching the known value.
