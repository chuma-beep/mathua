# Slutsky's Theorem

**Slutsky's theorem:** if $X_n$ converges in distribution to $X$ and $Y_n$ converges in probability to a constant $c$, then sums and products converge in distribution to the corresponding combinations with $c$.

## Mixing the two modes

The theorem lets one factor converge weakly while the other collapses to a constant. The constant-limit factor is strong enough to be treated as a fixed number in the limit, so the weak factor keeps its distributional limit. This mix of modes is exactly what appears when a statistic is divided by a random but consistent scale estimate.

## Replacing a random scale

In practice the denominator of a test statistic is rarely constant, but it is usually a consistent estimate of a fixed scale. Slutsky's theorem justifies replacing it by its probability limit, so the standardised statistic keeps its normal limit. This is the step that makes t-type statistics asymptotically normal.

## From continuous mapping

The theorem follows from the continuous mapping theorem applied to the pair, together with the fact that a probability limit may be inserted as a constant. The product case needs the weak factor to be bounded in probability, which tightness supplies. Every step is an application of weak convergence to a continuous function of the pair.

## Theorem (Slutsky's theorem)

Suppose $X_n\Longrightarrow X$ and $Y_n\to c$ in probability for a constant $c$. Then $X_n+Y_n\Longrightarrow X+c$, $X_nY_n\Longrightarrow cX$, and if $c\neq0$, $X_n/Y_n\Longrightarrow X/c$.

## Proof

The map $(x,y)\mapsto x+y$ is continuous, and the pair $(X_n,Y_n)$ converges in distribution to $(X,c)$ because one coordinate converges in distribution and the other collapses to a constant. The continuous mapping theorem then gives the sum. The same argument applies to the product. For the quotient, $1/Y_n\to1/c$ in probability because $c\neq0$ and the reciprocal is continuous away from zero, and the product rule applies to $X_n$ and $1/Y_n$. The boundedness in probability of $X_n$, which follows from convergence in distribution, keeps the product well behaved.

## Worked example

A sample of size $100$ has mean $5.2$ and sample standard deviation $2.0$. Test the null hypothesis $\mu=5$ using the statistic $t=(\bar X-5)/(s/\sqrt{100})$.

**Step 1.** The standard error is $s/\sqrt n=2.0/10=0.2$.

**Step 2.** $t=(5.2-5)/0.2=1.0$.

**Step 3.** By Slutsky, $t$ has the same limit law as $(\bar X-5)/(\sigma/\sqrt n)$, which is standard normal, because $s\to\sigma$ in probability.

**Answer.** $t=1.0$, referred to the standard normal distribution, giving a two-sided $p$-value near $0.32$.

**Check.** The computation uses $s$ in place of $\sigma$ and still refers $t$ to the normal table, which is exactly the substitution the theorem licenses; the $t$ distribution would be the exact choice at finite $n$.

### Common mistake

applying Slutsky when the scale estimate converges to a random limit rather than a constant. The theorem needs a constant $c$; a denominator that keeps its own randomness changes the limit law.
