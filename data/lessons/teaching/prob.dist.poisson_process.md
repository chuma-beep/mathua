# The Poisson Process

**Poisson process:** arrivals occur so that the number in an interval of length $t$ is Poisson with mean $\lambda t$, and the counts in disjoint intervals are independent.

## Arrivals as a Poisson count

The count of arrivals in an interval of length $t$ has a Poisson distribution whose mean is the rate times the length. Its probability of exactly $k$ arrivals is $e^{-m} m^k / k!$ with $m = \lambda t$. The single parameter $m$ carries both the rate and the length of the window, which is why only the product matters.

## Worked: a rate over an interval

If the mean number of arrivals in the interval is two, the chance of exactly one arrival is $e^{-2} \cdot 2 = 0.270671$ to six places. The chance of no arrival at all is $e^{-2} = 0.135335$. Computing the whole distribution from the single mean is the routine part of a Poisson model.

## Waiting times are exponential

The time from one arrival to the next is exponential with rate $\lambda$, and the interarrival times are independent. The exponential has no memory, so the expected wait does not depend on how long the current gap has already lasted. This is the continuous counterpart of the geometric waiting time in a sequence of trials, and it links the process to the memoryless property.

## Theorem (the Poisson process)

A Poisson process of rate $\lambda$ has counts $N(t)$ Poisson with mean $\lambda t$ and independent increments, and the waiting times between arrivals are independent exponentials with rate $\lambda$; consequently $P(N(t)=k)=e^{-\lambda t}(\lambda t)^k/k!$.

## Proof

Split $[0,t]$ into $n$ small intervals of length $t/n$. Each contributes an arrival with probability about $\lambda t/n$ independently, so the count is approximately binomial with parameters $n$ and $\lambda t/n$, whose limit is Poisson with mean $\lambda t$ by the previous result. Independence of increments follows because disjoint intervals use disjoint sets of trials, and the waiting time to the first arrival has $P(T>t)=P(N(t)=0)=e^{-\lambda t}$, the exponential tail.

## Worked example

Calls arrive at rate 2 per minute. Find the probability of exactly 5 calls in 3 minutes and the mean waiting time between calls.

**Step 1.** $\lambda t=6$.

**Step 2.** $P(N=5)=e^{-6}6^5/120=0.002479\cdot64.8=0.1606$.

**Step 3.** Mean gap $1/\lambda=0.5$ minutes.

**Answer.** $P(N(3)=5)=0.1606$ and the mean interarrival time is 0.5 minutes.

**Check.** $e^{-6}\cdot7776/120=e^{-6}\cdot64.8$, and $6^5/120=7776/120=64.8$, so the arithmetic is exact before rounding.

### Common mistake

treating the rate as the count. At rate 2 per minute the expected count over 3 minutes is 6, not 2, and the exponential gap mean is half a minute, not two.
