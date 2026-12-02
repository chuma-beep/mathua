# The Memoryless Property

**Memoryless:** A lifetime is memoryless when $P(X > s + t \mid X > s) = P(X > t)$ for all positive $s$ and $t$. The geometric and exponential distributions have this property.

## No memory of the past

The conditional probability that the lifetime exceeds $s + t$, given that it already exceeded $s$, equals the unconditional probability of exceeding $t$. Age carries no information: a used item is as good as a new one, in the model. This is a strong assumption that fits waiting times between independent events and discrete success counts, and it is clearly false for a machine that wears out.

## Worked: the geometric distribution

For a geometric variable counting trials until the first success, $P(X > n) = (1-p)^n$. Then $P(X > s + t \mid X > s) = (1-p)^{s+t}/(1-p)^s = (1-p)^t = P(X > t)$. The calculation works because the survival probabilities are powers, so the ratio depends only on the remaining time. The exponential distribution has the same power structure in continuous time.

## Why only two distributions

The memoryless equation forces the survival function to satisfy $S(s+t) = S(s)S(t)$, and the only well-behaved nonnegative solutions are exponentials. Discrete trials give the geometric distribution; continuous time gives the exponential. This uniqueness is why the property is a strong modelling claim rather than a general convenience: adopting it commits the model to one shape.

## Theorem (the memoryless property characterises the geometric law)

A positive integer-valued variable is memoryless, $P(X>m+n\mid X>m)=P(X>n)$ for all $m,n\ge0$, if and only if it is geometric; the exponential law is the analogous continuous case.

## Proof

For geometric $X$, $P(X>k)=q^k$, so $P(X>m+n\mid X>m)=q^{m+n}/q^m=q^n=P(X>n)$. Conversely, memorylessness gives $P(X>m+n)=P(X>m)P(X>n)$, so $g(k)=P(X>k)$ satisfies $g(m+n)=g(m)g(n)$; a nonincreasing solution is $g(k)=q^k$ for some $q\in[0,1]$, which is the geometric tail.

## Worked example

A die is rolled until a 6 appears; you have already rolled three non-6s. Find $P(\text{need at least 3 more})$.

**Step 1.** $P(X>6\mid X>3)=q^3=(5/6)^3$.

**Step 2.** $(5/6)^3=0.5787$.

**Step 3.** The three wasted rolls contribute nothing, which is the content of the property.

**Answer.** $0.5787$, the same as the probability of at least three rolls at the start.

**Check.** The conditional probability equals $P(X>3)$ computed directly, and the ratio $P(X>6)/P(X>3)=q^6/q^3=q^3$ confirms it.

### Common mistake

applying memorylessness to a distribution that lacks it, such as the uniform count of rolls capped at six, where knowing three failures does change the remaining distribution.
