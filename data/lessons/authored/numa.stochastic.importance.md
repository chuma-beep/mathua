# Importance sampling for integrals

Importance sampling draws from a proposal distribution and reweights each sample. It concentrates work where the integrand matters, which helps when rare events dominate.

## The weight

The estimator averages \(f(X)p(X)/q(X)\) with \(X\sim q\). The ratio \(p/q\) is the likelihood ratio or weight.

## Variance

The variance is small when q resembles the integrand times p. A proposal with thinner tails than the integrand gives infinite variance.

## Diagnostics

The effective sample size is \((\sum w_i)^{2}/\sum w_i^{2}\). It falls below n when a few weights dominate.

To check your understanding, form the likelihood ratio, match proposal to integrand and compute the effective size.

Importance sampling works when the proposal is shaped like the thing being measured.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (importance sampling reweights to the region that matters)

To estimate $I=E_p[f(X)]$ by sampling from $q$,
$$\hat I=\frac1N\sum_i f(X_i)\frac{p(X_i)}{q(X_i)},\qquad X_i\sim q,$$
which is unbiased and has variance small when $q$ resembles $|f|p$.

## Proof

Taking expectations under $q$: $E_q[f p/q]=\int f(p/q)q=\int fp=I$, so the estimator is unbiased. Its variance is $E_q[f^2p^2/q^2]-I^2$, which is minimised by $q\propto|f|p$; the Cauchy-Schwarz inequality shows that this choice attains the lower bound $(\int|f|p)^2-I^2$, which can be zero when $f$ has constant sign.

## Worked example

**Step 1.** Estimate $P(X>4)$ for $X\sim N(0,1)$, true value $3.17\times10^{-5}$.
**Step 2.** Plain sampling with $10^6$ draws gives no observations beyond 4, so the estimate is 0.
**Step 3.** Sampling from $N(4,1)$ and weighting by the likelihood ratio $p/q$ gives an estimate with relative standard error about $5\%$.

**Answer.** plain Monte Carlo fails, importance sampling gives $3.2\times10^{-5}$ with $5\%$ relative error.

**Check.** The likelihood ratio at a draw near 4 is about $e^{-8}$, which restores the correct small probability from a sample that lands in the tail.

### Common mistake

using a proposal with heavier tails than the target but forgetting the weight; the estimator is then biased and can be arbitrarily wrong.
