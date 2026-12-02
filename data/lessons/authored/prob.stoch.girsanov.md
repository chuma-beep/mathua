# Girsanov's theorem

Girsanov's theorem changes the drift of a Brownian motion by reweighting the probability measure with an exponential martingale.

## The density

The Radon-Nikodym density is the exponential of a stochastic integral minus half its quadratic variation.

## Effect on drift

Under the new measure, \(B_t-\int\theta_s ds\) is a Brownian motion, so the drift is removed.

## Condition

The density is a true martingale when Novikov's condition holds, which bounds the exponential moment of the squared drift.

To check your understanding, build the exponential martingale, shift the process and state Novikov.

Girsanov moves drift into the measure.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Change of drift by a change of measure)

Let \(B\) be a Brownian motion under \(P\) and let \(\theta\) be adapted with \(\mathbb{E}\exp(\tfrac12\int_0^T\theta_s^2ds)<\infty\). Define
\[
\frac{dQ}{dP}\Big|_{\mathcal{F}_T}=\exp\Big(-\int_0^T\theta_s\,dB_s-\tfrac12\int_0^T\theta_s^2ds\Big).
\]
Then under \(Q\), the process \(\tilde B_t=B_t+\int_0^t\theta_s\,ds\) is a Brownian motion. Equivalently, a process with drift \(-\theta\) under \(P\) becomes driftless under \(Q\), which is why Girsanov is used to remove a drift.

## Proof

Let \(Z_t\) be the exponential martingale on the right with \(T\) replaced by \(t\). Ito's formula gives \(dZ_t=-\theta_tZ_t\,dB_t\), so \(Z\) is a positive local martingale and, under the integrability condition, a martingale with \(\mathbb{E}[Z_T]=1\). Hence \(Q\) is a probability measure.

Fix \(u\) and set \(M_t=\exp(iu\tilde B_t+\tfrac12u^2t)\). Under \(P\),
\[
d\tilde B_t=dB_t+\theta_t\,dt,
\]
so Ito's formula applied to \(M_t\) gives
\[
dM_t=M_t\big(iu\,dB_t+iu\theta_t\,dt+\tfrac12u^2dt-\tfrac12u^2dt\big)=iuM_t\,dB_t,
\]
using that the drift of \(\tilde B\) is \(-\theta\) in the exponent. Thus \(M\) is a \(P\)-local martingale. Multiplying by \(Z_t\) and applying the product rule produces a \(P\)-local martingale, so \(\mathbb{E}_Q[M_t]=\mathbb{E}_P[Z_tM_t]=\mathbb{E}_P[Z_0M_0]=1\). Therefore \(\mathbb{E}_Q[e^{iu\tilde B_t}]=e^{-u^2t/2}\), which is the characteristic function of a centred Gaussian with variance \(t\). Continuous paths are preserved, so \(\tilde B\) is a \(Q\)-Brownian motion.

## Worked example

Let \(B\) be a \(P\)-Brownian motion and let \(X_t=B_t+\mu t\) with constant \(\mu\). We want the measure \(Q\) under which \(X\) is a Brownian motion. Take \(\theta_t=\mu\). Then
\[
\frac{dQ}{dP}\Big|_{\mathcal{F}_T}=\exp\big(-\mu B_T-\tfrac12\mu^2T\big).
\]
For \(\mu=1\), \(T=1\), and the event \(X_1\le 0\), which is \(\{B_1\le -1\}\),
\[
Q(X_1\le0)=\mathbb{E}_P\big[1_{\{B_1\le-1\}}e^{-B_1-1/2}\big].
\]
Completing the square in the Gaussian integral gives \(\Phi(-1+1)=\Phi(0)=\tfrac12\), as required for a standard normal under \(Q\).

**Answer.** Under \(Q\) the process \(X_t=B_t+t\) is a standard Brownian motion, and \(Q(X_1\le0)=1/2\).

**Check.** Under \(P\), \(X_1\sim N(1,1)\), so \(P(X_1\le0)=\Phi(-1)\approx0.1587\). The two measures assign different probabilities to the same event but are mutually absolutely continuous on \(\mathcal{F}_1\), which is exactly what the density accomplishes.

### Common mistake

The density is not \(\exp(-\int\theta\,dB+\tfrac12\int\theta^2)\). The sign of the quadratic term is fixed by \(\mathbb{E}[Z_T]=1\); with a plus sign the expectation is \(e^{\int\theta^2}\), which is not one except in the trivial case.
