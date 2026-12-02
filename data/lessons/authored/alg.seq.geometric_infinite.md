# Infinite geometric series

An infinite geometric series adds the terms of a geometric sequence forever. It can have a finite sum when each term is smaller than the one before.

## When the sum exists

The series \(a+ar+ar^2+\cdots\) converges exactly when \(|r|<1\). In that case its sum is \(S=a/(1-r)\).

If \(|r|\ge 1\), the terms do not shrink to zero, so the series diverges and has no finite sum.

## Finding the ratio

If the first term and the sum are known, solve \(S=a/(1-r)\) for \(r\). Rearranging gives \(r=1-a/S\).

The ratio must satisfy \(|r|<1\). A computed ratio outside that range means the data cannot describe a convergent series.

## Finding the first term

Rearrange the sum formula as \(a=S(1-r)\). This is useful when a model gives the long-run total and the decay rate.

For example, a series with ratio \(1/3\) and sum 12 has first term \(12(2/3)=8\).

A repeating decimal is a geometric series in disguise. For instance, \(0.333\ldots\) has first term \(3/10\) and ratio \(1/10\), so its sum is \(1/3\).

## Theorem (sum of a convergent geometric series)

For $|r|<1$, $\sum_{k=0}^\infty ar^k=\dfrac{a}{1-r}$; for $|r|\ge1$ the series diverges unless $a=0$.

## Proof

The partial sum is $S_n=a(1-r^n)/(1-r)$ for $r\neq1$, obtained by subtracting $rS_n$ from $S_n$. As $n\to\infty$, $r^n\to0$ exactly when $|r|<1$, so $S_n\to a/(1-r)$. If $|r|\ge1$ the terms do not tend to zero, or they have constant modulus, so no finite sum exists.

## Worked example

Evaluate $1+\tfrac12+\tfrac14+\cdots$.

**Step 1.** $a=1$, $r=\tfrac12$.

**Step 2.** $S=1/(1-\tfrac12)=2$.

**Step 3.** The partial sums $1,1.5,1.75,1.875$ approach 2.

**Answer.** 2.

**Check.** The third partial sum is $1.75$, within $0.25$ of 2, matching the remaining tail $a r^3/(1-r)=0.25$.

### Common mistake

Applying the formula with $|r|>1$, which returns a negative number for a series whose terms grow.
