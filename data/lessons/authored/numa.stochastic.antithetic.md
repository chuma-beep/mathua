# Antithetic variates

Antithetic variates pair each sample with a negatively correlated partner. The average of the pair has lower variance when the response is monotone.

## Pairing

For a uniform input U the partner is 1-U. The pair average is used as one observation, so n pairs cost 2n evaluations.

## Variance

If the two responses have correlation \(\rho\), the pair average has variance \(\tfrac{\sigma^{2}}{2}(1+\rho)\). Negative correlation therefore helps.

## Limits

For a non-monotone response the correlation can be positive and the variance can rise. The method is cheap but not universally beneficial.

To check your understanding, reflect the uniform, use the correlation and check monotonicity.

Antithetic sampling is a free variance reduction only when the response is monotone.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (antithetic pairs help only when the responses are negatively correlated)

Averaging $f(U)$ and $f(1-U)$ for $U\sim\mathrm{Unif}(0,1)$ gives variance $\frac{\sigma^2}{2}(1+\rho)$, where $\rho=\mathrm{Corr}(f(U),f(1-U))$; the variance falls below $\sigma^2/2$ exactly when $\rho<0$.

## Proof

The average of two variables each with variance $\sigma^2$ has variance $\frac14(\sigma^2+\sigma^2+2\rho\sigma^2)=\frac{\sigma^2}{2}(1+\rho)$. For a monotone $f$ on $[0,1]$ the values at $U$ and $1-U$ move in opposite directions, so $\rho<0$ and the variance is reduced; for a symmetric or non-monotone $f$ the correlation can be positive and the method then hurts.

## Worked example

**Step 1.** Estimate $\int_0^1e^xdx$: $f(U)=e^U$ is increasing, so $f(U)$ and $f(1-U)$ are negatively correlated.
**Step 2.** With $N=1000$ pairs the empirical correlation is $-0.97$.
**Step 3.** The variance factor is $0.5(1-0.97)=0.015$ of a single sample's variance, equivalent to about 66 times as many independent draws.

**Answer.** variance factor $0.015$, an efficiency gain of about 66.

**Check.** The two values $e^{0.1}=1.105$ and $e^{0.9}=2.460$ average to $1.782$, close to the truth $1.718$, showing that each pair brackets the answer.

### Common mistake

applying antithetic sampling to a symmetric integrand such as $\cos(2\pi U)$; the correlation is then positive and the variance rises.
