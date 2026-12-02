# Convolution of Random Variables

**Convolution** gives the distribution of a sum of independent random variables from the distributions of the summands.

## Sums of independent variables

If $X$ and $Y$ are independent, then means add and variances add:
$$E[X+Y] = E[X] + E[Y], \qquad \operatorname{Var}(X+Y) = \operatorname{Var}(X) + \operatorname{Var}(Y).$$
Named families often stay inside the same family. Independent Poisson variables add their rates. Independent normal variables add their means and their variances. A sum of independent Bernoulli variables with the same success probability is binomial.

## The convolution formula

For discrete variables the mass of a sum is a sum over all splits of the target value:
$$P(X+Y=k) = \sum_x P(X=x)P(Y=k-x).$$
For continuous variables the same idea becomes an integral:
$$f_{X+Y}(z) = \int_{-\infty}^{\infty} f_X(x) f_Y(z-x)\,dx.$$
The formula uses independence: the joint probability of the pair factors into the product of the two marginal probabilities.

## Discrete and continuous examples

Let $X$ and $Y$ be independent Bernoulli variables with success probability $1/2$. Their sum is 0 with probability $1/4$, 1 with probability $1/2$, and 2 with probability $1/4$. The middle value has two possible splits, so its probability is doubled.

For continuous variables, let $X$ and $Y$ be independent uniform variables on the interval from 0 to 1. Their sum has a triangular density: it rises from 0 to 1 and then falls back to 0. At the midpoint the density is 1. At a point one quarter of the way from an endpoint it is $1/4$. Two independent exponential variables with rate $\lambda$ add to a gamma variable with shape 2 and rate $\lambda$.

## Theorem (the convolution formula)

If $X$ and $Y$ are independent with densities $f_X$ and $f_Y$, then $Z=X+Y$ has density
$$f_Z(z)=\int_{-\infty}^{\infty} f_X(x)\,f_Y(z-x)\,dx,$$
and in the discrete case $P(Z=k)=\sum_x P(X=x)P(Y=k-x)$. The formula expresses the law of a sum, and it is what makes the normal, Poisson and gamma families closed under addition.

## Proof

Condition on $Y=y$. Given that value, $Z\le z$ exactly when $X\le z-y$, so
$$P(Z\le z)=\int F_X(z-y)\,f_Y(y)\,dy.$$
Differentiating with respect to $z$ moves the derivative inside the integral because $f_X$ is the derivative of $F_X$, giving
$$f_Z(z)=\int f_X(z-y)\,f_Y(y)\,dy.$$
Substituting $x=z-y$ turns this into the stated convolution. The discrete case is the same argument with sums replacing integrals, and independence is what lets the conditional law of $X$ given $Y=y$ equal the marginal $f_X$.

## Worked example

Let $X$ and $Y$ be independent exponential variables with rate $2$. Find the density of $Z=X+Y$ at $z=1$.

**Step 1.** For $z>0$ the integrand is nonzero when $0<x<z$, so
$$f_Z(z)=\int_0^z 4e^{-2x}e^{-2(z-x)}\,dx.$$

**Step 2.** The exponentials multiply to $e^{-2z}$, which does not depend on $x$, so the integral is $4e^{-2z}\int_0^z dx=4ze^{-2z}$.

**Step 3.** At $z=1$, $f_Z(1)=4e^{-2}=0.5413$.

**Answer.** $f_Z(z)=4ze^{-2z}$ for $z>0$, so $f_Z(1)=0.5413$.

**Check.** The result is the gamma density with shape 2 and rate 2. Its integral is one, and its mean is $2/2=1$, which equals the sum of the two exponential means.

### Common mistake

adding the densities, $f_Z=f_X+f_Y$. Adding densities gives total mass two and describes a mixture, not a sum; the sum of two rates-2 exponentials is gamma with shape 2, not exponential with rate 4.
