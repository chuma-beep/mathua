# Proof by Contradiction

**Contradiction:** To prove $P$, assume $\lnot P$ and derive something false, $Q\land\lnot Q$; then $\lnot P$ is impossible, so $P$ holds. This differs from contrapositive, which proves $\lnot Q\to\lnot P$ directly without deriving anything false.

## Worked: sqrt(2) is irrational

Assume $\sqrt2=p/q$ with $p,q$ positive integers in lowest terms:
1. Squaring gives $2q^2=p^2$, so $p^2$ is even and hence $p$ is even, say $p=2r$.
2. Then $2q^2=4r^2$, so $q^2=2r^2$ and $q$ is even too.
3. Both $p$ and $q$ even contradicts lowest terms, so the assumption is false.

So $\sqrt2$ cannot be written as a fraction: it is irrational.

## Worked: infinitely many primes

Assume only finitely many primes exist, $p_1,\dots,p_k$:
1. Form $N=p_1\cdots p_k+1$, one more than their product.
2. $N>1$ has some prime divisor $p$, and $p$ cannot be any $p_i$ since $N$ leaves remainder 1 upon division by each $p_i$.
3. That $p$ is a prime off the list, contradicting completeness.

So no finite list holds all primes: there are infinitely many.

## Contradiction versus contrapositive

To show $P\to Q$ by contrapositive, assume $\lnot Q$ and deduce $\lnot P$: every step is a true implication, nothing false is derived. By contradiction, assume $P\land\lnot Q$ and force $Q\land\lnot Q$. In general, reach for contradiction when $\lnot P$ hands you a concrete equation or object to push until it breaks.

## Theorem (proof by contradiction)

To prove $P$, assume $\neg P$ and derive a falsehood. Since classical logic admits no true contradictions, $\neg P$ fails and $P$ holds.

## Proof

The argument establishes $\neg P\to\bot$, which is equivalent to $\neg\neg P$, and in classical logic $\neg\neg P\to P$. The derived falsehood must be a genuine contradiction: a statement and its negation, or a claim refuted by an already proved theorem.

## Worked example

Prove there are infinitely many primes.

**Step 1.** Suppose there are finitely many: $p_1,\dots,p_k$.

**Step 2.** Let $N=p_1p_2\cdots p_k+1$.

**Step 3.** Every $p_i$ divides the product, so dividing $N$ by $p_i$ leaves remainder $1$; hence no $p_i$ divides $N$.

**Step 4.** But $N>1$ has a prime factor, which must be some $p_i$. Contradiction.

**Answer.** The primes are infinite.

**Check.** For $p_1,p_2,p_3=2,3,5$ the construction gives $31$, itself prime, illustrating why the argument does not depend on $N$ being prime.

### Common mistake

Confusing contradiction with contrapositive, and deriving a falsehood from a false premise that was never the negation of the goal.
