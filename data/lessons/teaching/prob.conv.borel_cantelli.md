# The Borel-Cantelli Lemmas

**Borel-Cantelli lemmas:** if the probabilities of a sequence of events sum to a finite total then almost surely only finitely many occur, and if the events are independent with a divergent sum then almost surely infinitely many occur.

## The first lemma

If the total probability of the events is finite, the expected number of events that occur is finite, so infinitely many cannot occur with positive probability. No independence is assumed, which makes the lemma extremely flexible. It is the standard route from a summable estimate to an almost-sure statement.

## The second lemma

The converse needs independence. If the events are independent and their probabilities sum to infinity, then almost surely infinitely many of them occur. Independence is essential: a nested sequence of events with divergent probabilities can still have only the first few occur if they are not independent.

## Proving almost-sure results

Together the lemmas convert statements about sums of probabilities into statements about the limsup of a sequence of events. Almost-sure convergence of an estimator is usually shown by bounding the probability of a large error at each index and summing the bounds. The strong law of large numbers is the classical application.

## Theorem (the Borel-Cantelli lemmas)

Let $A_1,A_2,\dots$ be events. If $\sum_n P(A_n)<\infty$ then $P(A_n\text{ infinitely often})=0$. If the $A_n$ are independent and $\sum_n P(A_n)=\infty$ then $P(A_n\text{ infinitely often})=1$.

## Proof

For the first lemma, let $N=\sum_n\mathbf{1}_{A_n}$ count the events that occur. Tonelli gives $E[N]=\sum_nP(A_n)<\infty$, so $N$ is finite almost surely, which is exactly the statement that only finitely many $A_n$ occur. For the second, independence gives for $N<M$
$$P\!\left(\bigcap_{n=N}^{M}A_n^c\right)=\prod_{n=N}^{M}\bigl(1-P(A_n)\bigr)\le\exp\!\left(-\sum_{n=N}^{M}P(A_n)\right).$$
The partial sums diverge, so the product tends to zero as $M\to\infty$ for every fixed $N$. Hence $P(\bigcup_{n\ge N}A_n)=1$ for every $N$, and the intersection over $N$ also has probability one.

## Worked example

A fair coin is tossed repeatedly, and $A_n$ is the event that the first $n$ tosses are all heads. Find the probability that $A_n$ occurs infinitely often.

**Step 1.** $P(A_n)=2^{-n}$.

**Step 2.** $\sum_{n\ge1}2^{-n}=1<\infty$.

**Step 3.** The first lemma gives $P(A_n\text{ infinitely often})=0$.

**Answer.** Only finitely many of the events occur, with probability one; in fact at most one occurs, since $A_{n+1}\subset A_n$.

**Check.** The events are nested and dependent, yet the first lemma needs no independence and applies directly. The conclusion is consistent with the fact that a head run of every length still fails at some point.

### Common mistake

using the second lemma without independence. Take $A_n=A_1$ for every $n$, with $P(A_1)=1$. The probabilities sum to infinity but the event occurs either always or never, so infinitely often has probability one, not the conclusion the divergent sum would suggest for independent events.
