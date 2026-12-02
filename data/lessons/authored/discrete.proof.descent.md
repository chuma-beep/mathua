# Infinite descent

Infinite descent proves a statement by assuming a smallest counterexample and constructing a smaller one. The contradiction is with well-ordering, not with the statement directly.

## Well-ordering

Every nonempty set of positive integers has a least element. Descent uses that least element as the starting point.

## The descent step

From a counterexample the proof derives a strictly smaller counterexample. The construction must preserve the property that makes the example a counterexample.

## The contradiction

The smaller counterexample contradicts minimality. Hence no counterexample exists and the statement holds for all positive integers.

To check your understanding, assume a counterexample, construct a smaller witness and compare with minimality.

Descent is minimal-counterexample induction read backwards. The creative work is always the step that produces a smaller witness.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (infinite descent)

There is no infinite strictly decreasing sequence of natural numbers. Consequently, if assuming a property $P(n)$ forces a smaller $m<n$ with $P(m)$, and repeating always produces a smaller witness, then $P$ has no solution.

## Proof

A strictly decreasing sequence $n_0>n_1>n_2>\cdots$ in $\mathbb{N}$ is impossible: by induction every non-empty subset of $\mathbb{N}$ has a least element, so the set $\{n_k\}$ has a minimum $n_j$, contradicting $n_{j+1}<n_j$. The same well-ordering is what makes the descent argument terminate.

## Worked example

Show that $\sqrt{2}$ is irrational by descent.

**Step 1.** Suppose $\sqrt2=p/q$ with $p,q\in\mathbb{N}$ and $q$ minimal.

**Step 2.** Then $p^2=2q^2$, so $p^2$ is even, hence $p$ is even: $p=2r$.

**Step 3.** Substituting, $4r^2=2q^2$, so $q^2=2r^2$ and $q$ is even: $q=2s$.

**Step 4.** Then $\sqrt2=r/s$ with $s<q$, contradicting the minimality of $q$.

**Answer.** No such $p,q$ exist, so $\sqrt2\notin\mathbb{Q}$.

**Check.** The step that forces descent is the evenness of $q$, and the descent is strict because $s=q/2<q$ for $q>0$.

### Common mistake

Claiming descent without proving the new witness is strictly smaller. "We can repeat this" is only valid when a measure in $\mathbb{N}$ decreases at each step.
