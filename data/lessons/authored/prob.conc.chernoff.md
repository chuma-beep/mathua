# Chernoff bounds

Chernoff bounds turn a moment generating function into an exponential tail bound. The exponent is then optimised to make the bound as small as possible.

## The moment generating function

The moment generating function of X is the expectation of e to the tX. For a Bernoulli variable with success probability p, it is one minus p plus p e to the t. Its derivatives at zero give the moments.

## Optimising the exponent

The Chernoff bound is e to the minus t a times the moment generating function at t. Differentiating the logarithm with respect to t gives the optimal exponent. For a one-sided event the boundary value often gives the best simple choice.

## The tail bound

Substituting the chosen exponent into the bound gives a numerical upper bound on the tail probability. The bound is exact as an inequality, though it is usually not tight. It is most useful when the moment generating function has a simple closed form.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section so the three moves stay connected.

## Theorem (Chernoff bound)

Let \(X=\sum_{i=1}^n X_i\) with \(X_i\) independent Bernoulli\((p_i)\), and let
\(\mu=\mathbb{E}[X]\). For every \(\delta>0\),
\[
\Pr(X\ge(1+\delta)\mu)
\le \left(\frac{e^{\delta}}{(1+\delta)^{1+\delta}}\right)^{\mu}.
\]
For \(0<\delta<1\),
\[
\Pr(X\le(1-\delta)\mu)
\le \left(\frac{e^{-\delta}}{(1-\delta)^{1-\delta}}\right)^{\mu}.
\]

## Proof

For any \(t>0\), Markov's inequality applied to \(e^{tX}\) gives
\[
\Pr(X\ge a)\le e^{-ta}\,\mathbb{E}[e^{tX}].
\]
Independence factorises the moment generating function, and
\(1-p_i+p_i e^{t}\le e^{p_i(e^{t}-1)}\) by \(1+u\le e^{u}\). Hence
\[
\mathbb{E}[e^{tX}]\le \exp\left(\mu(e^{t}-1)\right),
\]
so \(\Pr(X\ge a)\le \exp\left(\mu(e^{t}-1)-ta\right)\). Choose \(e^{t}=1+\delta\), so
\(t=\ln(1+\delta)\) and \(a=(1+\delta)\mu\). The exponent becomes
\[
\mu\left(\delta-(1+\delta)\ln(1+\delta)\right),
\]
which is \(\mu\ln\!\left(e^{\delta}/(1+\delta)^{1+\delta}\right)\). The lower tail is
the same argument with \(t<0\) and \(e^{t}=1-\delta\).

## Worked example

Take \(n=100\) independent Bernoulli\((1/2)\) variables, so \(\mu=50\), and bound
the probability that \(X\ge 75\). Here \(\delta=(75-50)/50=0.5\). The base of the
bound is
\[
\frac{e^{0.5}}{1.5^{1.5}} = \frac{1.648721}{1.837117} = 0.897446.
\]
Raising to the power \(\mu=50\) gives
\[
0.897446^{50} = e^{50\ln 0.897446} = e^{-5.40988} = 0.004469.

**Answer.** \(\Pr(X\ge75)\le0.00447\).

**Check.** \(\ln 0.897446=-0.108198\), and \(50\cdot(-0.108198)=-5.40988\), whose
exponential is \(0.004469\).

### Common mistake

A Chernoff bound is an upper bound, not an estimate of the tail probability. Here
the true value is about \(10^{-11}\), so the bound is loose by many orders of
magnitude. Its purpose is to certify exponential decay, not to report a numerical
probability.
