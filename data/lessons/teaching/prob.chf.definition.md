# Characteristic Functions

**Characteristic function:** the function $\varphi(t) = E[e^{itX}]$ of the real parameter $t$, the Fourier transform of the distribution of $X$.

## Definition and existence

The modulus of the exponential is one for every real $t$, so the expectation is finite for every distribution, discrete or continuous, light-tailed or heavy-tailed. This universal existence is the great advantage over the moment generating function, which may fail to be finite. The function is bounded by one and uniformly continuous.

## Reading off familiar laws

A Bernoulli variable taking zero and one with probability one half each has transform one half plus one half times the exponential. A normal variable with mean zero and variance one has transform the exponential of minus half the square. Recognising these transforms is how the limit theorems identify their limit laws.

## Why they are used

Independence turns the transform of a sum into a product, so a sum of many independent terms has a transform that is a high power of a single one. Taking logarithms turns that power into a simple factor of the index. The central limit theorem and the continuity theorem both exploit exactly this simplification.

## Theorem (existence and basic properties of the characteristic function)

For a real random variable $X$ the characteristic function $\varphi(t)=E[e^{itX}]$ is defined for every $t\in\mathbb{R}$, satisfies $\varphi(0)=1$ and $|\varphi(t)|\le1$, is uniformly continuous, and determines the distribution of $X$ uniquely.

## Proof

Since $|e^{itX}|=1$, the expectation exists by boundedness and $|\varphi(t)|\le E|e^{itX}|=1$. At $t=0$ the integrand is one, so $\varphi(0)=1$. For uniform continuity,
$$|\varphi(t+h)-\varphi(t)|\le E\bigl|e^{i(t+h)X}-e^{itX}\bigr|=E\bigl|e^{ihX}-1\bigr|,$$
and the right side does not depend on $t$ and tends to zero as $h\to0$ by dominated convergence, because $|e^{ihX}-1|\le2$ and it tends to zero pointwise. Uniqueness is the Fourier inversion theorem: the distribution is recovered from $\varphi$ by integrating $e^{-itx}\varphi(t)$ against a smoothing kernel.

## Worked example

Let $X$ be Bernoulli with $P(X=1)=P(X=0)=1/2$. Evaluate its characteristic function at $t=\pi$ and check the bound.

**Step 1.** $\varphi(t)=\tfrac12e^{0}+\tfrac12e^{it}=\tfrac12(1+e^{it})$.

**Step 2.** At $t=\pi$, $e^{i\pi}=-1$, so $\varphi(\pi)=\tfrac12(1-1)=0$.

**Step 3.** In general $|\varphi(t)|=\tfrac12|1+e^{it}|=|\cos(t/2)|\le1$.

**Answer.** $\varphi(\pi)=0$ and $|\varphi(t)|=|\cos(t/2)|\le1$.

**Check.** At $t=0$, $\cos0=1$, so $\varphi(0)=1$, and the value at $\pi$ is the first zero of the transform, which corresponds to the symmetry of the two-point law.

### Common mistake

confusing the characteristic function with the moment generating function and claiming it may be infinite. The factor $e^{itX}$ has modulus one, so the characteristic function always exists; it is $E[e^{tX}]$ that can diverge.
