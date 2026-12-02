# The coupon collector

The coupon collector collects one of \(n\) equally likely coupons per draw. The expected time to complete the set grows like \(n\log n\).

## Expected time

The waiting time for the \(k\)-th new coupon is geometric with success probability \((n-k+1)/n\), so the expectations sum to \(nH_n\).

## Tail

Concentration around the harmonic sum follows from independence of the waiting times.

## Variants

Unequal coupon probabilities change the constants but not the logarithmic order.

To check your understanding, wait for a new coupon, use independence and unequal probabilities.

Collecting all coupons takes about n log n draws.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Coupon collector)

Draw coupons independently and uniformly from \(n\) types until all \(n\) have
appeared, and let \(T\) be the number of draws. Then
\[
\mathbb{E}[T] = nH_n,
\qquad
H_n = 1+\frac12+\cdots+\frac1n,
\]
and for every \(c>0\),
\[
\Pr(T > n\ln n + cn) \le e^{-c}.
\]

## Proof

Let \(T_k\) be the number of draws needed to pass from \(k-1\) distinct coupons
to \(k\). While \(k-1\) types are held, each draw is new with probability
\((n-k+1)/n\), so \(T_k\) is geometric with mean \(n/(n-k+1)\). The phases are
independent because the draws are independent and uniform. Summing the means,
\[
\mathbb{E}[T] = \sum_{k=1}^{n}\frac{n}{n-k+1} = n\sum_{j=1}^{n}\frac1j = nH_n.
\]
For the tail, after \(m\) draws some coupon is missing with probability at most
\[
n\left(1-\frac1n\right)^m \le n e^{-m/n}
\]
by a union bound and \(1-x\le e^{-x}\). Put \(m=n\ln n+cn\). Then the bound is
\(n e^{-\ln n-c}=e^{-c}\).

## Worked example

Take \(n=4\) coupons. Then
\[
\mathbb{E}[T] = 4\left(1+\frac12+\frac13+\frac14\right)
= 4\cdot 2.083333 = 8.333333.
\]
The four phase means are \(4/4=1\), \(4/3=1.3333\), \(4/2=2\) and \(4/1=4\), which
sum to the same number. For the tail with \(c=1\), the bound is
\(\Pr(T>4\ln 4+4)=\Pr(T>9.5454)\le e^{-1}=0.3679\).

**Answer.** \(\mathbb{E}[T]=8.3333\) draws, and the tail bound is \(0.3679\).

**Check.** \(1+0.5+0.333333+0.25=2.083333\) and \(4\cdot 2.083333=8.333333\); the phase
means \(1+1.333333+2+4\) also give \(8.333333\).

### Common mistake

The expected time is not about \(n\) on the grounds that most draws bring a new
coupon. Early phases are short, but the last coupon alone needs \(n\) draws on
average. The phase means rise from \(1\) to \(n\), and the final phase dominates the
harmonic sum.
