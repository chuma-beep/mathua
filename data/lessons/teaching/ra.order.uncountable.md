# The Uncountability of the Reals

**Uncountable:** a set that cannot be listed as a sequence; the reals are uncountable, so no enumeration can contain every real number.

## Cantor's diagonal argument

Suppose, for contradiction, that the real numbers could be listed. Write each listed number as an infinite decimal and look at the diagonal: the first digit of the first number, the second digit of the second, and so on. Build a new decimal whose nth digit differs from the nth diagonal digit, choosing digits other than nought and nine so the number has a unique expansion. The new number differs from the nth listed number in its nth digit, for every n, so it is missing from the list. No listing can be complete.

## Consequences

Uncountability immediately separates the reals from the rationals and the integers, both of which are countable. Every set that contains an interval of reals is uncountable, because a copy of the interval sits inside it. The transcendental numbers are uncountable, since the algebraic numbers are countable and removing a countable set from an uncountable one leaves an uncountable remainder. So almost every real number is transcendental, even though individual transcendence is hard to prove.

## A contrast with measure

Cardinality and length measure are different ideas, and the reals show it. Any countable set has measure zero, because its points can be covered by intervals of arbitrarily small total length. Yet the interval from nought to one has length one while containing uncountably many more points than any countable set. A set can be small in cardinality and large in measure, or the reverse; the diagonal argument is about counting, not about length.

## Theorem (The reals are uncountable)

There is no surjection $\mathbb{N} \to \mathbb{R}$.

## Proof

Suppose $x_1, x_2, \ldots$ listed every real. Build nested closed intervals: start with $I_1 = [0,1]$ and, having chosen $I_n$ of positive length, split it into three equal closed thirds and let $I_{n+1}$ be a third that omits $x_n$. Then $I_{n+1} \subseteq I_n$, each $I_n$ is closed and bounded, and the lengths are $3^{-n} \to 0$. By the nested interval property there is a single point $x \in \bigcap_n I_n$. Since $x \in I_{n+1}$ and $x_n \notin I_{n+1}$, $x \ne x_n$ for every $n$, contradicting that the list was complete.

## Worked example

Show the interval $(0,1)$ is uncountable.

**Step 1.** A bijection $(0,1) \to \mathbb{R}$ exists, for instance $x \mapsto \tan(\pi(x - 1/2))$.

**Step 2.** If $(0,1)$ were countable, composing with this bijection would make $\mathbb{R}$ countable.

**Step 3.** $\mathbb{R}$ is uncountable by the theorem, so $(0,1)$ is not countable.

**Answer.** $|(0,1)| = |\mathbb{R}| > |\mathbb{N}|$.

**Check.** The map is strictly increasing, continuous and onto, with inverse $\frac{1}{2} + \frac{1}{\pi}\arctan y$, so it really is a bijection.

### Counterexample

One might hope to cover $\mathbb{R}$ with countably many thin sets, and algebraic numbers suggest the attempt: they are countable, being roots of the countably many nonzero polynomials with integer coefficients, yet they miss $\pi$ and $e$. The countable union is genuinely smaller, and a countable cover by intervals is worse still, since each interval has positive length and the union of countably many intervals of lengths $\ell_n > 0$ can be all of $\mathbb{R}$ only if $\sum \ell_n = \infty$ and the arrangement is dense, which the diagonal argument shows cannot enumerate every point.
