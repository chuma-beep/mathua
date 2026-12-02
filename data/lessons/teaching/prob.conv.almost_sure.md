# Almost-Sure Convergence

**Almost-sure convergence:** a sequence converges to $X$ when the set of outcomes on which the numerical sequence $X_n$ converges to $X$ has probability one.

## Convergence on almost every path

Almost-sure convergence is first a statement about each outcome separately: fix an outcome and the numbers $X_n$ must settle down to $X$. The exceptional outcomes where this fails form a set of probability zero. This pointwise reading is what makes it stronger than convergence in probability, which only controls the size of large deviations.

## It implies convergence in probability

If the numbers converge almost everywhere then the tail probabilities of a fixed-size departure must vanish, so almost-sure convergence implies convergence in probability. For the converse, a sequence converging in probability always has a subsequence converging almost surely, which is often enough for applications. The two modes are linked by this subsequence theorem.

## Borel-Cantelli as the tool

The usual way to prove almost-sure convergence is the first Borel-Cantelli lemma, which turns a summable sequence of tail probabilities into the statement that only finitely many bad events occur. That gives the convergence on a probability-one set directly. Almost-sure results are therefore usually built from summability estimates.

## Theorem (almost-sure convergence and Borel-Cantelli)

If $X_n\to X$ almost surely, then $X_n\to X$ in probability. Conversely, if for every $\varepsilon>0$
$$\sum_{n\ge1}P(|X_n-X|>\varepsilon)<\infty,$$
then $X_n\to X$ almost surely.

## Proof

For the first claim, the event that $X_n$ fails to be within $\varepsilon$ of $X$ infinitely often has probability zero under almost-sure convergence, so its probability tends to zero, which is convergence in probability. For the second, fix $\varepsilon>0$ and let $A_n=\{|X_n-X|>\varepsilon\}$. The hypothesis says $\sum P(A_n)<\infty$, so the first Borel-Cantelli lemma gives $P(A_n\text{ infinitely often})=0$. On the complement, only finitely many $n$ have $|X_n-X|>\varepsilon$, so $X_n\to X$ for every $\varepsilon$ and hence almost surely.

## Worked example

Let $X_n=1$ on an event $A_n$ with $P(A_n)=n^{-2}$ and $X_n=0$ otherwise, with the events independent. Determine the almost-sure limit.

**Step 1.** $\sum_{n\ge1}n^{-2}=\pi^2/6<\infty$.

**Step 2.** Borel-Cantelli gives $P(A_n\text{ infinitely often})=0$.

**Step 3.** Hence for almost every outcome $X_n=0$ for all large $n$, so $X_n\to0$ almost surely.

**Answer.** $X_n\to0$ almost surely.

**Check.** The same conclusion holds in probability: $P(|X_n|>\varepsilon)=n^{-2}\to0$. Here the summability is strong enough to upgrade probability convergence to almost-sure convergence.

### Common mistake

assuming that convergence in probability implies almost-sure convergence. The typewriter sequence on the unit interval, a moving block of indicator functions whose widths shrink to zero, converges in probability to zero but has no almost-sure limit, because every outcome is hit infinitely often.
