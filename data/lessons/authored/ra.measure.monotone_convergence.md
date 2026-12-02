# The monotone convergence theorem

The monotone convergence theorem says the integral of an increasing sequence of nonnegative functions converges to the integral of the pointwise limit.

## Increasing integrals

If the functions increase pointwise, their integrals increase. The limit of the integrals is the integral of the limit. No domination is needed because the functions are nonnegative and monotone.

## Indicator sequence

The indicators of expanding intervals increase to the indicator of the union. Their integrals are the measures of the intervals. The limit integral is the measure of the union.

## Finite measure

On a set of finite measure, a constant sequence has a finite integral. The theorem still applies because the sequence is increasing. The finite measure keeps the limit finite.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Monotone convergence theorem)

Let $0 \le f_1 \le f_2 \le \cdots$ be measurable with $f_n \to f$ pointwise. Then $\int f_n \to \int f$.

## Proof

The integrals increase to a limit $L \le \int f$. For the reverse inequality take a simple $s \le f$ and $0 < c < 1$; the sets $E_n = \{f_n \ge cs\}$ increase to $X$, so $\int f_n \ge c\int_{E_n} s \to c\int s$ by continuity of measure from below. Hence $L \ge c\int s$ for every $c < 1$ and every simple $s \le f$, so $L \ge \int f$.

## Worked example

Compute $\lim_n \int_0^1 n\mathbf{1}_{(0,1/n)}$.

**Step 1.** Each integrand is $n$ on an interval of length $1/n$, so its integral is $1$.

**Step 2.** For each fixed $x > 0$, eventually $x > 1/n$ and the integrand is $0$; at $x = 0$ it is also $0$.

**Step 3.** The pointwise limit is $0$, so the monotone convergence theorem does not apply, since the sequence is not increasing.

**Answer.** The integrals are all $1$ while the limit function is $0$, a genuine failure for non-monotone sequences.

**Check.** Monotonicity fails: $f_2(x) = 2$ on $(0,1/2)$ is $0$ where $f_1 = 1$ on $(0,1)$ was positive, so $f_1 \not\le f_2$.

### Counterexample

Monotonicity is essential, as the moving bump shows: the mass escapes to a point. Fatou's lemma is the correct substitute, giving only $\int \liminf f_n \le \liminf \int f_n$, which here reads $0 \le 1$ and permits the strict inequality.
