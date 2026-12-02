# Polylogarithms

The polylogarithm extends the logarithm and the dilogarithm, and at 1 it returns the zeta function.

## Definition

\(\operatorname{Li}_{s}(z)=\sum_{n\ge1}z^{n}/n^{s}\) for \(|z|<1\), continued analytically beyond the disk.

## At one

\(\operatorname{Li}_{s}(1)=\zeta(s)\) whenever the series converges, so the polylogarithm packages the zeta values.

## Dilogarithm

\(\operatorname{Li}_{1}(z)=-\log(1-z)\), and \(\operatorname{Li}_{2}(1)=\pi^{2}/6\).

To check your understanding, write the series, set z to one and use the logarithm case.

The polylogarithm is a one-parameter family that starts at the logarithm.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (polylogarithm series and the $s=2$ dilogarithm)

For $|z| < 1$, $\operatorname{Li}_s(z) = \sum_{n\ge1}\frac{z^n}{n^s}$; the series converges absolutely and, for $\operatorname{Re}s > 1$, also on $|z| = 1$. Moreover $\operatorname{Li}_1(z) = -\ln(1-z)$ and $\operatorname{Li}_2(1) = \zeta(2) = \pi^2/6$.

## Proof

Absolute convergence for $|z|<1$ follows from $|z|^n/n^{\operatorname{Re}s} \le |z|^n$. On $|z|=1$ the bound $\sum n^{-\operatorname{Re}s}$ converges when $\operatorname{Re}s>1$. $\operatorname{Li}_1$ is the geometric series integrated term by term. At $z=1$, $\operatorname{Li}_2(1) = \sum n^{-2} = \zeta(2)$, which is $\pi^2/6$.

## Worked example

Evaluate $\operatorname{Li}_2(1/2)$ from the series and compare with the identity $\operatorname{Li}_2(1/2) = \dfrac{\pi^2}{12} - \dfrac{(\ln 2)^2}{2}$.

**Step 1.** Terms: $0.5 + 0.125 + 0.05556 + 0.03125 + 0.02 + \cdots$.

**Step 2.** Summing twenty terms gives $0.58224$.

**Step 3.** The identity gives $\dfrac{9.8696}{12} - \dfrac{0.48045}{2} = 0.82247 - 0.24023 = 0.58224$.

**Answer.** $0.58224$.

**Check.** The two independent routes agree to five decimals, and the value lies below $\zeta(2)$ as expected since all terms are positive and $1/2 < 1$.

### Common mistake

Using $\operatorname{Li}_2(z) = -\ln(1-z)$ (that is $\operatorname{Li}_1$). The dilogarithm is the integral of $-\ln(1-z)/z$; at $z=1/2$ the mistake would give $\ln 2 = 0.693$, not $0.582$.
