# The Ito isometry

The Ito isometry turns a second moment of a stochastic integral into an ordinary integral of a squared integrand.

## Statement

For adapted \(H\), the expectation of the square of \(\int H\,dB\) equals the expectation of \(\int H^2\,dt\).

## Use

It lets a stochastic integral be treated as an \(L^2\) object, so convergence arguments apply as they do for deterministic integrals.

## A check

For constant \(H=c\) on \([0,t]\), the integral is \(cB_t\), whose variance is \(c^2t\).

To check your understanding, square the integral, place the integral in L2 and take a constant integrand.

The isometry converts stochastic variance into a deterministic integral.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (The Ito isometry)

For a progressively measurable \(f\) with \(\mathbb{E}\int_0^T f_s^2ds<\infty\),
\[
\mathbb{E}\Big[\Big(\int_0^T f_s\,dB_s\Big)^2\Big]=\mathbb{E}\int_0^T f_s^2\,ds .
\]
The identity extends the integral from simple integrands to the whole \(L^2\) space and makes \(\int f\,dB\) a square-integrable martingale.

## Proof

For a simple integrand \(f=\sum_{k=1}^n a_k1_{(t_{k-1},t_k]}\) with bounded \(\mathcal{F}_{t_{k-1}}\)-measurable \(a_k\), the increment \(\Delta B_k\) is independent of \(a_k\) and has mean zero and variance \(t_k-t_{k-1}\). Expanding the square,
\[
\mathbb{E}\Big(\sum_{k=1}^n a_k\Delta B_k\Big)^2
=\sum_{k=1}^n\mathbb{E}[a_k^2]\,(t_k-t_{k-1}),
\]
because every cross term has a factor \(\mathbb{E}[\Delta B_k]=0\) or \(\mathbb{E}[\Delta B_j\Delta B_k]=0\) for \(j\ne k\). The right side is \(\mathbb{E}\int_0^T f_s^2ds\). For general \(f\), choose simple \(f^{(n)}\to f\) in \(L^2(dP\times ds)\). The linear map \(f\mapsto\int f\,dB\) is an isometry on the dense simple class, so it extends uniquely to the closure with the same norm identity.

## Worked example

Take \(f_s=s\) on \([0,T]\). Then
\[
\mathbb{E}\Big(\int_0^T s\,dB_s\Big)^2=\int_0^T s^2ds=\frac{T^3}{3}.
\]
With \(T=2\) the variance is \(8/3\approx2.6667\) and the standard deviation is \(\sqrt{8/3}\approx1.6330\).

**Answer.** The variance is \(T^3/3\); for \(T=2\) it is \(8/3\) and the standard deviation is about \(1.6330\).

**Check.** The direct computation agrees: \(X_T=\int_0^T s\,dB_s\) is Gaussian with mean zero, and its variance is \(T^3/3\) by the isometry. For \(T=1\) this gives \(1/3\), which is also \(\mathrm{Var}(B_1^2/2-B_1/2)\) after integration by parts.

### Common mistake

The isometry is not \(\mathbb{E}\int f_s^2\,dB_s\). The right side is a stochastic integral and is random; the isometry equates the expectation of a squared integral to an ordinary time integral of a squared integrand.
