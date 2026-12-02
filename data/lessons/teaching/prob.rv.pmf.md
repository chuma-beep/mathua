# The Probability Mass Function

**Mass function:** For a discrete random variable, the mass function is $p(x) = P(X = x)$. The masses are nonnegative and sum to one over the values of the variable.

## Masses sum to one

The values of a discrete random variable form a countable set, and the events that the variable equals each value are disjoint. Countable additivity makes their probabilities sum to the probability of the whole space, which is one. A list of numbers is a valid mass function exactly when it is nonnegative and its total is one, and normalising any list of positive weights produces such a function.

## Worked: normalising weights

A random variable takes four outcomes with weights two, four, six and eight. Their total is twenty, so the mass of the last outcome is $8/20 = 0.4$. Each weight divided by the total gives a probability, and the four probabilities now sum to one. Normalising by the total is the general recipe for turning counts or weights into a mass function.

## From masses to the CDF

The distribution function of a discrete variable is the running total of the masses: $F(x)$ is the sum of $p(v)$ over all values $v$ at most $x$. It is flat between values and jumps by exactly one mass at each value, so the mass function is recoverable from the jumps. This is why a discrete distribution can be described by either object, and each is built from the other.

## Theorem (probability mass functions sum to one)

A discrete random variable has mass function $p(x)=P(X=x)$, with $p(x)\ge0$ and $\sum_xp(x)=1$ over its countable support; the expectation is $\sum_xxp(x)$.

## Proof

The events $\{X=x\}$ over distinct $x$ are disjoint with union $\Omega$, so additivity gives $\sum_xp(x)=P(\Omega)=1$. Nonnegativity is inherited from $P$. The expectation formula is the definition for discrete variables, absolutely convergent when $\sum_x|x|p(x)<\infty$.

## Worked example

A Poisson variable with mean $\lambda$ has $p(k)=e^{-\lambda}\lambda^k/k!$. Check normalisation and compute $P(X=2)$ for $\lambda=3$.

**Step 1.** $\sum_{k\ge0}p(k)=e^{-\lambda}\sum_k\lambda^k/k!=e^{-\lambda}e^{\lambda}=1$.

**Step 2.** $p(2)=e^{-3}\cdot9/2=0.04979\cdot4.5=0.2240$.

**Step 3.** $P(X\ge1)=1-p(0)=1-0.04979=0.9502$.

**Answer.** $P(X=2)=0.2240$ and $P(X\ge1)=0.9502$.

**Check.** The masses $0.0498,0.1494,0.2240,0.2240,0.1680$ for $k=0$ to $4$ sum to $0.8152$, consistent with the remaining tail mass $0.1848$.

### Common mistake

using $p(k)$ as a probability for ranges, or summing over all integers when the support is only nonnegative.
