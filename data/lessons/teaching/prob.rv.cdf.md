# The Distribution Function

**Distribution function:** $F(x) = P(X \le x)$. It is non-decreasing and right-continuous, with limit zero at minus infinity and limit one at plus infinity.

## Accumulating probability

The distribution function gathers all the probability up to the point $x$. Monotonicity follows because the events $\{X \le x\}$ grow as $x$ increases. Right-continuity is a convention that matches the use of a closed inequality, and the two endpoint limits record that the variable is finite with probability one. Together these properties characterise distribution functions completely.

## Worked: an interval

The probability that $X$ falls in the interval $(a, b]$ is $F(b) - F(a)$, because subtracting the accumulated probability below $a$ leaves the probability of the interval ending at $b$. If the distribution function jumps at a point, the size of the jump is the probability that $X$ equals that point exactly. Continuous random variables have no jumps, so every single point has probability zero.

## Jumps and densities

A distribution function is a step function exactly when the random variable is discrete. It is an integral of a density, and hence continuous, when the random variable is continuous. The general distribution function may do both: a staircase with a smooth part between the steps. This is why one object, the distribution function, describes every random variable without a case split.

## Theorem (properties of the distribution function)

$F(x)=P(X\le x)$ is nondecreasing, right-continuous, has $\lim_{x\to-\infty}F=0$ and $\lim_{x\to\infty}F=1$, and $P(a<X\le b)=F(b)-F(a)$. The jumps of $F$ are the point masses.

## Proof

Monotonicity comes from $\{X\le x\}\subseteq\{X\le y\}$ for $x\le y$. Right-continuity comes from continuity of probability from above applied to the decreasing events $\{X\le x+1/n\}$, whose intersection is $\{X\le x\}$. The limits follow from continuity from below and above applied to $\{X\le -n\}$ and $\{X\le n\}$, whose unions are $\varnothing$ and $\Omega$. The difference formula is additivity on $(-\infty,a]\cup(a,b]$.

## Worked example

Let $X$ be 0 with probability $0.4$ and uniform on $(0,1]$ with probability $0.6$. Find $F$ and $P(0.5<X\le1)$.

**Step 1.** For $x<0$, $F(x)=0$.

**Step 2.** For $0\le x<1$, $F(x)=0.4+0.6x$.

**Step 3.** For $x\ge1$, $F(x)=1$.

**Step 4.** $P(0.5<X\le1)=F(1)-F(0.5)=1-(0.4+0.3)=0.3$.

**Answer.** $F$ jumps by $0.4$ at $0$ and rises linearly with slope $0.6$ on $[0,1]$; $P(0.5<X\le1)=0.3$.

**Check.** $F(0)-F(0^-)=0.4$, the point mass at 0, and $0.4+0.6\cdot0.5=0.7$ at $x=0.5$ as used.

### Common mistake

writing $P(0.5<X\le1)=1-F(0.5)$ and thereby including the atom at 0, which the strict inequality excludes.
