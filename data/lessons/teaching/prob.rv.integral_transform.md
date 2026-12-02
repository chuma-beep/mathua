# The Probability Integral Transform

This lesson develops the definition, the main calculation and the interpretation of the idea.

## Uniform from any continuous CDF

If $X$ has a continuous distribution function $F$, then

$$U=F(X)$$

has a uniform distribution on the interval from zero to one. This is the probability integral transform. The reason is that $F$ maps the support of $X$ onto the unit interval and preserves cumulative probability.

The result fails at atoms. A discrete variable has jumps in $F$, and the transformed variable is not continuous, so the uniform conclusion needs the continuous case.

## Simulating from a distribution

The transform runs in reverse for simulation. Draw $U$ uniform on the unit interval and set

$$X=F^{-1}(U).$$

Then $X$ has distribution $F$. For an exponential variable with rate $\lambda$, the quantile function is $x=-\ln(1-u)/\lambda$, so a uniform draw becomes an exponential draw after a logarithm.

The inverse need not have a closed form. Numerical inversion, rejection sampling or specialised algorithms are used when it does not.

## Checking a model

The transform is also a diagnostic. If a fitted distribution is correct, the transformed observations should look uniform. A histogram or a uniform quantile plot that departs from flatness points to a mismatch in the tails or the centre.

The check is not a proof, especially with a small sample, but it is a fast way to see whether a fitted model is plausible before a formal test is chosen.

## Theorem (the probability integral transform)

Let $X$ have a continuous, strictly increasing distribution function $F$. Then $U=F(X)$ is uniform on $(0,1)$. Conversely, if $U$ is uniform on $(0,1)$, then $X=F^{-1}(U)$ has distribution function $F$.

## Proof

For $0\le u\le1$,
$$P(U\le u)=P(F(X)\le u)=P(X\le F^{-1}(u))=F\bigl(F^{-1}(u)\bigr)=u,$$
which is the uniform distribution function. The second statement is the same computation read backwards: $P(F^{-1}(U)\le x)=P(U\le F(x))=F(x)$. Strict increase is what makes $F^{-1}$ a genuine inverse; when $F$ has flat pieces the quantile function is defined by an infimum and the conclusion still holds for the induced law.

## Worked example

Let $X$ be exponential with rate $2$, so $F(x)=1-e^{-2x}$ for $x\ge0$. Find the draw that corresponds to $u=0.5$.

**Step 1.** Solve $1-e^{-2x}=0.5$, so $e^{-2x}=0.5$.

**Step 2.** Take logarithms: $-2x=\ln 0.5=-0.6931$.

**Step 3.** $x=0.6931/2=0.3466$.

**Answer.** $X=0.3466$ when $U=0.5$.

**Check.** Substituting back, $F(0.3466)=1-e^{-0.6931}=1-0.5=0.5$, so the quantile and the distribution function agree.

### Common mistake

applying the transform to a discrete variable. If $X$ takes the values 0 and 1 with probability one half each, then $F(X)$ takes only the values $0.5$ and $1$, which is not uniform on the unit interval.
