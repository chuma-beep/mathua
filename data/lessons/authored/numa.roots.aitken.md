# Aitken acceleration

Aitken acceleration estimates the limit of a slowly converging sequence from three consecutive terms. It removes the dominant geometric error.

## The delta-squared correction

For three iterates, the correction uses \(\Delta x_n=x_{n+1}-x_n\) and \(\Delta^2x_n=x_{n+2}-2x_{n+1}+x_n\).

The accelerated estimate is \(x_n-(\Delta x_n)^2/\Delta^2x_n\). It extrapolates the geometric tail to its limit.

The denominator can be small, so compute the differences before dividing.

## Why it works for geometric error

If the error shrinks by a constant factor each step, the iterates have the form \(L+Cr^n\). Aitken acceleration recovers \(L\) exactly.

A ratio close to 1 means slow convergence. The correction can then remove most of the remaining error in one step.

A ratio near 0 means the sequence is already fast, so acceleration helps less.

## When it helps

Aitken acceleration is useful for linearly convergent fixed-point iteration. It can be applied repeatedly to the accelerated sequence.

It can amplify noise when differences are tiny or when the error is not geometric. Check the sequence before trusting the estimate.

If the acceleration produces a value far outside the range of the iterates, suspect a near-zero denominator.

## Theorem (Aitken extrapolation accelerates linear convergence)

For a sequence converging linearly with ratio $\lambda$, Aitken's $\Delta^2$ process
$$\hat x_k=x_k-\frac{(x_{k+1}-x_k)^2}{x_{k+2}-2x_{k+1}+x_k}$$
removes the leading geometric error and leaves $O(\lambda^2)$ relative error per application.

## Proof

Model $x_k=x^*+C\lambda^k$. Then the differences are $C\lambda^k(\lambda-1)$ and $C\lambda^k(\lambda-1)^2$, so the quotient is $C\lambda^k$ and subtracting it leaves $x^*$ exactly for a pure geometric error. For a sequence with additional terms the residual is $O(\lambda^{2k})$ relative.

## Worked example

Accelerate the sequence $x_k=1+2^{-k}$ from $x_0=1.5$, $x_1=1.25$, $x_2=1.125$.
**Step 1.** First differences are $-0.25$ and $-0.125$, so the second difference is $0.125$.
**Step 2.** The correction is $(-0.25)^2/0.125=0.0625/0.125=0.5$.
**Step 3.** Then $\hat x_0=1.5-0.5=1.0$.

**Answer.** $\hat x_0=1$, the exact limit, in one extrapolation.

**Check.** The three terms satisfy $x_{k+1}-1=0.5(x_k-1)$ with ratio $\lambda=0.5$, which is the model the formula assumes; without that ratio the extrapolation has no reason to be exact.

### Common mistake

Applying Aitken to a sequence that is not linearly convergent, where the model $C\lambda^k$ does not hold and the correction can make the estimate worse.
