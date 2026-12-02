# The Binomial Distribution

**The binomial distribution** counts successes in a fixed number of independent trials with the same success probability.

## Bernoulli trials

A Bernoulli trial has two outcomes, usually called success and failure. Repeat the trial $n$ times, independently, with success probability $p$ on every trial. The random variable $X$ records the total number of successes. Its possible values are the integers from 0 to $n$.

The order of the successes does not matter for the count, but different orders are different outcomes. For example, with three trials the sequences $SFF$, $FSF$ and $FFS$ all produce one success, so the probability of exactly one success is three times the probability of any one sequence.

## The binomial probability formula

The number of sequences with exactly $k$ successes is the binomial coefficient
$$\binom{n}{k} = \frac{n!}{k!(n-k)!}.$$
Each such sequence has probability $p^k(1-p)^{n-k}$, so
$$P(X=k) = \binom{n}{k} p^k(1-p)^{n-k}.$$
For five trials with success probability 0.4, the chance of exactly two successes is
$$\binom{5}{2}(0.4)^2(0.6)^3 = 10 \cdot 0.16 \cdot 0.216 = 0.3456.$$
The binomial coefficients account for all orderings and the powers account for the successes and failures.

## Mean and variance

The mean number of successes is $np$. The variance is $np(1-p)$, and the standard deviation is its square root. These formulas come from adding $n$ independent Bernoulli variables, each with mean $p$ and variance $p(1-p)$.

The variance is largest when $p=0.5$ and shrinks toward zero as $p$ approaches 0 or 1. A binomial count is therefore most predictable when the trials are strongly biased and least predictable when success and failure are equally likely.

## Theorem (the binomial distribution)

The number of successes in $n$ independent trials with success probability $p$ has mass function $p(k)=\binom nk p^k(1-p)^{n-k}$, mean $np$ and variance $np(1-p)$.

## Proof

A particular sequence of $k$ successes and $n-k$ failures has probability $p^k(1-p)^{n-k}$ by independence, and there are $\binom nk$ such sequences. For the moments, write $X$ as a sum of indicators $X_i$ of success on trial $i$; then $E[X]=\sum E[X_i]=np$ and, because the indicators are independent, $\mathrm{Var}(X)=\sum\mathrm{Var}(X_i)=np(1-p)$.

## Worked example

A fair coin is tossed 10 times. Find $P(X=7)$ and the mean.

**Step 1.** $\binom{10}{7}=120$.

**Step 2.** $p^7(1-p)^3=2^{-10}=0.0009766$.

**Step 3.** $P(X=7)=120\cdot0.0009766=0.1172$.

**Step 4.** Mean $10\cdot0.5=5$.

**Answer.** $P(X=7)=0.1172$ and the mean is 5.

**Check.** The masses for $k=0$ to $10$ sum to 1, and the distribution is symmetric about 5 because $p=0.5$.

### Common mistake

omitting the binomial coefficient, which counts the arrangements and is what makes the distribution sum to one.
