# The Central Limit Theorem

**Central limit theorem:** If $X_1, \dots, X_n$ are independent and identically distributed with mean $\mu$ and finite variance $\sigma^2$, the standardised sum $(S_n - n\mu)/(\sigma\sqrt{n})$ converges in distribution to the standard normal.

## Standardising the sum

The sum $S_n$ has mean $n\mu$ and variance $n\sigma^2$, so subtracting the mean and dividing by the standard deviation produces a variable with mean zero and variance one. The theorem says that this standardised variable forgets the shape of the original distribution and approaches the standard normal as $n$ grows. The sample mean is the same statement divided by $n$, with variance $\sigma^2/n$.

## Worked: standardising a value

Take one hundred independent variables with mean one and standard deviation two. The sum has mean one hundred and standard deviation twenty. The value one hundred and ten therefore standardises to $(110 - 100)/20 = 0.5$, a $z$-score of one half. Tables of the standard normal then approximate the probability that the sum is at most that value.

## What it does and does not say

The theorem is about the distribution of the standardised sum, not about the raw values, and it needs the variance to be finite. It says nothing about how fast the convergence is; that is the subject of the Berry-Esseen bound, which uses the third moment. Nor does it require the original variables to be normal, which is exactly why the normal distribution appears so widely as a limit.

## Theorem (The Lindeberg-Levy central limit theorem)

Let \(X_1,X_2,\dots\) be independent and identically distributed with mean \(\mu\) and finite variance \(\sigma^2>0\), and let \(S_n=X_1+\cdots+X_n\). Then
\[
\frac{S_n-n\mu}{\sigma\sqrt n}\ \Longrightarrow\ N(0,1),
\]
where the arrow denotes convergence in distribution.

## Proof

Standardise \(Y_i=(X_i-\mu)/\sigma\), so \(\mathbb{E}[Y_i]=0\) and \(\mathrm{Var}(Y_i)=1\). The characteristic function \(\varphi\) of \(Y_1\) has the expansion
\[
\varphi(u)=1-\frac{u^2}{2}+o(u^2)
\]
as \(u\to0\), because the first moment vanishes and the second is one. Write \(Z_n=n^{-1/2}\sum_{i=1}^nY_i\). Independence makes the characteristic function of the sum the product of the individual functions, so
\[
\varphi_{Z_n}(t)=\varphi\big(t/\sqrt n\big)^n
=\Big(1-\frac{t^2}{2n}+o\big(\tfrac1n\big)\Big)^n .
\]
Taking logarithms,
\[
n\log\Big(1-\frac{t^2}{2n}+o\big(\tfrac1n\big)\Big)
=n\Big(-\frac{t^2}{2n}+o\big(\tfrac1n\big)\Big)\to-\frac{t^2}{2}.
\]
Hence \(\varphi_{Z_n}(t)\to e^{-t^2/2}\), which is the characteristic function of \(N(0,1)\). Levy's continuity theorem turns pointwise convergence of characteristic functions into convergence in distribution.

### Common mistake

The theorem gives convergence in distribution, not convergence of densities. A lattice variable such as a standardised binomial has a probability mass function that oscillates and does not converge pointwise; only the cumulative distribution converges. A local limit theorem needs extra conditions, such as a lattice span and a smoothness assumption.
