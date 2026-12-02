# Martingale representation

Every square-integrable martingale adapted to a Brownian filtration is a stochastic integral against that Brownian motion.

## Statement

For such a martingale \(M_t\), there is an adapted \(H\) with \(M_t=M_0+\int_0^t H_s dB_s\).

## Consequence

The Brownian motion is the only source of randomness, so hedging strategies can replicate any square-integrable claim.

## Uniqueness

The integrand is unique up to equality almost everywhere in time and probability.

To check your understanding, start from the initial value, replicate a claim and compare two integrands.

Brownian filtrations have a single generator.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Brownian martingale representation)

Let \(B\) be a Brownian motion with its completed filtration and let \(X\) be square integrable and \(\mathcal{F}_T\)-measurable. Then there is a progressively measurable \(H\) with \(\mathbb{E}\int_0^T H_s^2ds<\infty\) such that
\[
X=\mathbb{E}[X]+\int_0^T H_s\,dB_s\quad\text{almost surely.}
\]
In particular every square-integrable martingale of the Brownian filtration is a stochastic integral with respect to \(B\).

## Proof

The proof identifies the space of stochastic integrals with the whole \(L^2(\mathcal{F}_T)\). Let \(\mathcal{H}\) be the closure in \(L^2\) of \(\{\int_0^T h_s\,dB_s: h\) simple\(\}\). By the Ito isometry, \(\mathcal{H}\) is a closed subspace. If \(\mathcal{H}\) were not all of \(L^2(\mathcal{F}_T)\), there would be a nonzero \(Y\in L^2(\mathcal{F}_T)\) orthogonal to it, so
\[
\mathbb{E}\Big[Y\int_0^T h_s\,dB_s\Big]=0
\]
for every simple \(h\). Choosing \(h_s=1_{(u,v]}\) times a bounded \(\mathcal{F}_u\)-measurable set gives \(\mathbb{E}[Y(B_v-B_u)]=0\), and a monotone class argument extends this to \(\mathbb{E}[Yg]=0\) for every bounded \(\mathcal{F}_T\)-measurable \(g\). Taking \(g=Y\) gives \(\mathbb{E}[Y^2]=0\), so \(Y=0\). Hence \(\mathcal{H}=L^2(\mathcal{F}_T)\), and \(X-\mathbb{E}[X]\) is a stochastic integral.

## Worked example

Let \(X=B_T^2\). Since \(\mathbb{E}[B_T^2]=T\), the representation should be
\[
B_T^2=T+\int_0^T 2B_s\,dB_s .
\]
Indeed, Ito's formula applied to \(f(x)=x^2\) gives \(dB_t^2=2B_t\,dB_t+dt\), and integrating from \(0\) to \(T\) yields the display. With \(T=1\) and \(B_1=0.5\), the left side is \(0.25\); the right side is \(1\) plus the stochastic integral, which must equal \(-0.75\) along this path.

**Answer.** \(H_s=2B_s\), so \(B_T^2=T+\int_0^T2B_s\,dB_s\); at \(T=1\), \(B_1=0.5\) the integral equals \(-0.75\).

**Check.** Taking expectations gives \(\mathbb{E}[B_T^2]=T\). Taking variances gives
\[
\mathrm{Var}\Big(\int_0^T2B_s\,dB_s\Big)=4\int_0^T\mathbb{E}[B_s^2]\,ds=4\int_0^Ts\,ds=2T^2,
\]
which is \(\mathrm{Var}(B_T^2)=3T^2-T^2=2T^2\), as it must be.

### Common mistake

The integrand is not \(H_s=B_s\). Ito gives \(2B_s\), because differentiating \(x^2\) produces the factor two. Using \(B_s\) halves the variance and fails the check above.
