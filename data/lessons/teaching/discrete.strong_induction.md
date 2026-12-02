# Strong Induction and Well-Ordering

**Strong induction:** To prove $P(n)$ for all $n\ge0$, show $P(0)$ and show that $P(k)$ for all $k<n$ implies $P(n)$. The hypothesis covers every smaller case, not just the predecessor. It is equivalent to ordinary induction and to well-ordering: every nonempty subset of $\mathbb N$ has a least element.

## Worked: every n > 1 factors into primes

Prove $P(n)$: "$n$ is a product of primes", using all smaller cases:
1. Base $P(2)$: 2 is prime, hence a (one-factor) product.
2. Fix $n>2$ and assume $P(k)$ for every $2\le k<n$; if $n$ is prime, done.
3. Else $n=ab$ with $1<a,b<n$, and both factor by hypothesis, so concatenate their factorizations for $n$.

So $P(n)$ holds for all $n$: factoring $n$ needs factors strictly below $n$, exactly what the strong hypothesis supplies.

## Worked: Fibonacci growth needs two priors

Prove $a_n<2^n$ for Fibonacci $a_1=a_2=1$, $a_n=a_{n-1}+a_{n-2}$:
1. Bases $P(1)$ and $P(2)$: $1<2$ and $1<4$ both hold.
2. Fix $n>2$ and assume $P(k)$ for all $k<n$; in particular $a_{n-1}<2^{n-1}$ and $a_{n-2}<2^{n-2}$.
3. Add: $a_n<2^{n-1}+2^{n-2}<2^{n-1}+2^{n-1}=2^n$.

So depth-2 recurrences force the strong form: ordinary induction's lone $P(n-1)$ never mentions $a_{n-2}$.

## Minimal counterexamples

Well-ordering proves the strong step by contradiction: if some $P(n)$ failed, the failing set has a least element $m$, and minimality makes $P(k)$ true for all $k<m$. The induction step then proves $P(m)$, contradicting the choice of $m$. In general, least-element arguments, strong induction, and ordinary induction are three faces of the same principle on $\mathbb N$.

## Theorem (strong induction)

If for every $n$ the truth of $P(k)$ for all $k<n$ implies $P(n)$, then $P(n)$ holds for all $n$.

## Proof

Assume the hypothesis and suppose some $n$ fails. By well-ordering there is a least failing $m$. Every $k<m$ satisfies $P(k)$, so the hypothesis gives $P(m)$, contradicting the choice of $m$. Hence no failure exists.

## Worked example

Prove every integer $n\ge 2$ is a product of primes.

**Step 1.** Base: $n=2$ is prime, hence a one-factor product.

**Step 2.** Let $n>2$ and assume the claim for all $2\le k<n$.

**Step 3.** If $n$ is prime, done. Otherwise $n=ab$ with $2\le a,b<n$.

**Step 4.** By the induction hypothesis $a$ and $b$ are products of primes, so $n$ is too.

**Answer.** Every $n\ge2$ factors into primes.

**Check.** $360=2^3\cdot3^2\cdot5$; the argument factors it at $a=36$, $b=10$ and recurses.

### Common mistake

Using ordinary induction where the step needs a smaller value that is not $n-1$. Product-of-primes is the standard case: the factors are smaller but arbitrary.
