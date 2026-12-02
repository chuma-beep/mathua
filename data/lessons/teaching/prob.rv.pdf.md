# The Probability Density Function

**Density:** A continuous random variable has a density $f$ with $P(a \le X \le b) = \int_a^b f(x)\,dx$ and $\int f(x)\,dx = 1$ over the whole line.

## Probability as area

For a continuous variable, probability is the area under the density over the interval of interest. The density itself is not a probability: it can exceed one on a short interval, and it carries units of probability per unit of the variable. Only its integral has the units of probability, which is why the two ideas must not be conflated.

## Worked: integrating a density

Let $X$ have density $f(x) = 2x$ on the unit interval and zero outside. Then $P(X \le a)$ is the integral of $2x$ from zero to $a$, which equals $a$ squared. At $a = 0.5$ this is 0.25, and at $a = 0.8$ it is 0.64. The density integrates to one over the whole interval, which confirms it is normalised.

## Points have probability zero

If $X$ is continuous, the probability that it equals any single value is zero, because an integral over a single point has zero width. That is why a density can be changed at finitely many points without affecting any probability, and why continuous models state intervals rather than exact values. A discontinuity in the density is harmless; a positive mass at a point is not allowed.

## Theorem (densities integrate to one)

A continuous random variable has density $f\ge0$ with $F(x)=\int_{-\infty}^{x}f(t)\,dt$ and $\int_{\mathbb R}f=1$; then $P(a<X\le b)=\int_a^bf(t)\,dt$, and single points have probability zero.

## Proof

The distribution function increases to $1$ as $x\to\infty$, so its limit is $\int_{\mathbb R}f$. For an interval, $P(a<X\le b)=F(b)-F(a)=\int_a^bf$ by additivity over the disjoint pieces $(-\infty,a]$ and $(a,b]$. A single point has probability $F(x)-F(x^-)=0$ because $F$ is continuous when a density exists.

## Worked example

The exponential density with rate $\lambda$ is $f(t)=\lambda e^{-\lambda t}$ for $t\ge0$. With $\lambda=2$ find $P(X>0.5)$.

**Step 1.** $\int_0^\infty2e^{-2t}dt=1$, so the normalisation holds.

**Step 2.** $P(X>0.5)=\int_{0.5}^\infty2e^{-2t}dt=e^{-1}=0.3679$.

**Step 3.** Equivalently $F(0.5)=1-e^{-1}=0.6321$ and $1-F(0.5)=0.3679$.

**Answer.** $P(X>0.5)=0.3679$.

**Check.** The mean is $1/\lambda=0.5$ and $P(X>0.5)=e^{-1}$, matching the memoryless identity $P(X>s+t\mid X>s)=P(X>t)$ at $s=0.5$, $t=0$.

### Common mistake

reading $f(x)$ as a probability. Here $f(0)=2>1$, which a probability cannot be; only integrals of $f$ are probabilities.
