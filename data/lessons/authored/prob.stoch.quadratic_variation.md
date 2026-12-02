# Quadratic variation

The quadratic variation of a process accumulates squared increments. Brownian motion has finite quadratic variation even though its paths have infinite total variation.

## Definition

For a partition with mesh tending to zero, the sum of squared increments converges in probability to the quadratic variation. For Brownian motion on \([0,t]\), that limit is \(t\).

## Why it matters

Ordinary calculus assumes squared increments vanish faster than the first power. Brownian paths violate that, so a second-order term survives in the Ito expansion.

## Computing it

For \(B_t\), the variation over \(n\) equal subintervals is a sum of \(n\) squared Gaussian increments whose expectation is the interval length.

To check your understanding, sum squared increments, compare with total variation and count the subintervals.

Quadratic variation is the correction term that makes stochastic calculus different.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Quadratic variation of a stochastic integral)

Let \(X_t=X_0+\int_0^t\mu_s\,ds+\int_0^t\sigma_s\,dB_s\), where the first integral has finite variation and the second is a stochastic integral. Then the quadratic variation of \(X\) is
\[
[X]_t=\int_0^t\sigma_s^2\,ds .
\]
The finite-variation part contributes nothing, because its increments are of order \(dt\) and their squares sum to zero.

## Proof

Along a partition \(0=t_0<t_1<\cdots<t_n=t\) with mesh tending to zero, write \(\Delta X_i=\Delta A_i+\Delta M_i\), where \(A\) is the finite-variation part and \(M=\int\sigma\,dB\). Expanding,
\[
\sum_i(\Delta X_i)^2=\sum_i(\Delta A_i)^2+2\sum_i\Delta A_i\Delta M_i+\sum_i(\Delta M_i)^2 .
\]
The first sum is bounded by the mesh times the total variation of \(A\) and tends to zero. The cross sum is bounded by \(\sup_i|\Delta A_i|\) times \(\sum_i|\Delta A_i||\Delta M_i|\), and the Cauchy-Schwarz inequality bounds the latter by the square roots of \(\sum(\Delta A_i)^2\) and \(\sum(\Delta M_i)^2\), both of which stay finite, so the cross term vanishes. For the martingale part, the Ito isometry on each increment gives
\[
\mathbb{E}\Big[\sum_i(\Delta M_i)^2\Big]=\sum_i\int_{t_{i-1}}^{t_i}\mathbb{E}[\sigma_s^2]\,ds=\int_0^t\mathbb{E}[\sigma_s^2]\,ds,
\]
and the variance of the sum tends to zero under the square-integrability of \(\sigma\). Hence the sum converges in probability to \(\int_0^t\sigma_s^2ds\).

## Worked example

Let \(X_t=B_t+t\). Here \(\mu_s=1\) and \(\sigma_s=1\), so \([X]_t=t\). Check directly on the partition with \(n\) equal steps of length \(1/n\) on \([0,1]\): the increment is \(\Delta B_i+1/n\), and
\[
\sum_i(\Delta X_i)^2=\sum_i(\Delta B_i)^2+\frac{2}{n}\sum_i\Delta B_i+\frac1n .
\]
The first term tends to \(1\), the second is \((2/n)B_1\to0\), and the third is \(1/n\to0\). So \([X]_1=1\), which equals \(\int_0^1 1\,ds\).

**Answer.** \([X]_t=t\), and on \([0,1]\) the partition sum converges to \(1\).

**Check.** Since \(X_1=B_1+1\sim N(1,1)\), \(\mathrm{Var}(X_1)=1=[X]_1\). The drift shifted the mean but not the variance, which is exactly the statement that finite variation does not enter the quadratic variation.

### Common mistake

The quadratic variation is not \((\int_0^t\sigma_sds)^2\). That expression is the square of a time integral and is not adapted in the right way; the correct object integrates \(\sigma^2\), not \(\sigma\). For constant \(\sigma=1\) on \([0,1]\) the two agree numerically, which is why the error survives simple checks.
