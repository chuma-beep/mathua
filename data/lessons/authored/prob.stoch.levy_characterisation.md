# Levy's characterisation

Levy's characterisation says a continuous local martingale with quadratic variation \(t\) is a Brownian motion.

## Statement

If \(M\) is a continuous local martingale started at zero and \([M]_t=t\), then \(M\) is a standard Brownian motion.

## Why continuity matters

Without continuity the jump part can carry the same quadratic variation, so the conclusion fails.

## Use

The criterion identifies Brownian motion from its martingale property and its variation alone, without checking Gaussian increments.

To check your understanding, start at zero, add a jump component and check the martingale property.

Variation plus the martingale property identifies Brownian motion.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Levy's characterisation of Brownian motion)

Let \(M\) be a continuous local martingale with \(M_0=0\) and quadratic variation \([M]_t=t\) for all \(t\). Then \(M\) is a standard Brownian motion. More generally, if \([M]_t=ct\), then \(M/\sqrt c\) is a standard Brownian motion.

## Proof

The proof shows that \(M\) has Gaussian independent increments. Fix \(u\) and consider
\[
Z_t=\exp\big(iuM_t+\tfrac12u^2t\big).
\]
Because \(M\) is continuous and \([M]_t=t\), Ito's formula for the exponential gives
\[
dZ_t=Z_t\Big(iu\,dM_t-\tfrac12u^2d[M]_t+\tfrac12u^2dt\Big)=iuZ_t\,dM_t .
\]
The \(dt\) terms cancel exactly because \(d[M]_t=dt\), so \(Z\) is a local martingale. It is bounded on compact time intervals by \(e^{u^2t/2}\), hence a true martingale. Therefore
\[
\mathbb{E}[Z_t\mid\mathcal{F}_s]=Z_s,
\]
which rearranges to
\[
\mathbb{E}\big[e^{iu(M_t-M_s)}\mid\mathcal{F}_s\big]=e^{-u^2(t-s)/2}.
\]
The conditional law of the increment is \(N(0,t-s)\) and does not depend on \(\mathcal{F}_s\), so increments over disjoint intervals are independent. Continuity was assumed, so \(M\) has all the defining properties of Brownian motion.

## Worked example

Let \(M_t=2B_t\), where \(B\) is a standard Brownian motion. Then \(M\) is continuous, \(M_0=0\), and \([M]_t=4[B]_t=4t\). Levy's theorem with \(c=4\) says \(M_t/2=B_t\) is standard Brownian, which is true by construction. Consequently \(M_1\sim N(0,4)\), and
\[
P(M_1\le 2)=P(B_1\le1)=\Phi(1)\approx0.8413 .

**Answer.** \(M/2\) is a standard Brownian motion, \(M_1\sim N(0,4)\), and \(P(M_1\le2)\approx0.8413\).

**Check.** The variance check is immediate: \(\mathrm{Var}(M_1)=[M]_1=4\). The probability follows after dividing by the standard deviation \(2\), since \(2/2=1\).

### Common mistake

The hypothesis \([M]_t=t\) cannot be replaced by \(\mathbb{E}[M_t^2]=t\). That weaker condition holds for many martingales that are not Brownian, for example \(M_t=\int_0^t\sigma_s\,dB_s\) with \(\mathbb{E}[\sigma_s^2]=1\) but random \(\sigma\). Levy needs the pathwise quadratic variation.
