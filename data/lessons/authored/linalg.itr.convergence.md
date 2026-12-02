# Convergence rates

A stationary iteration converges linearly when its error shrinks by a fixed factor per step. The factor is the spectral radius of the iteration matrix.

## Rate

After k steps the error is bounded by the spectral radius to the power k times the initial error. The logarithm of the reciprocal gives the asymptotic rate.

## Digits

The number of correct decimal digits gained per step is the negative logarithm base ten of the spectral radius. A radius near one therefore means slow progress.

## Acceleration

Chebyshev acceleration and Krylov methods improve on the plain rate by using information from earlier iterates. They do not change the underlying spectral radius.

To check your understanding, raise the radius to k, take a base-ten logarithm and use earlier iterates.

Linear convergence is an exponential decay, and the spectral radius is its decay constant.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the geometric error bound)

For a linear iteration $x_{k+1}=Tx_k+c$ with $\rho(T)<1$, any norm gives $\|e_k\|\le C\rho^k\|e_0\|$ for some $C\ge1$, and the step count to reach tolerance $\tau$ is at most $\log(\tau/C)/\log\rho$ with $\rho$ replaced by $\rho+\varepsilon$ for any $\varepsilon>0$.

## Proof

Gelfand's formula gives, for every $\varepsilon>0$, a norm with $\|T\|\le\rho+\varepsilon$. In that norm the error satisfies $\|e_{k+1}\|\le(\rho+\varepsilon)\|e_k\|$, hence the geometric bound, and solving $\tau\ge(\rho+\varepsilon)^k$ gives the step estimate. In a fixed norm $C$ absorbs the norm equivalence.

## Worked example

Take $\rho=0.5$, $\tau=10^{-6}$, $\|e_0\|=1$.

**Step 1.** Need $0.5^k\le10^{-6}$, that is $k\log_2 0.5\le-19.93$.

**Step 2.** So $k\ge19.93$, at least 20 iterations.

**Answer.** 20 iterations, and 40 for $\rho=0.7071$.

**Check.** $0.5^{20}=9.54\times10^{-7}$, just under the tolerance, and $0.5^{19}=1.91\times10^{-6}$ is not.

### Common mistake

Reading $\rho$ as the number of correct digits per iteration. The digits gained per step are $-\log_{10}\rho$, so $\rho=0.5$ gives about 0.3 digits.
