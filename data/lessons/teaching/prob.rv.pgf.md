# Probability Generating Functions

This lesson develops the definition, the main calculation and the interpretation of the idea.

## Encoding a count distribution

For a nonnegative integer-valued random variable, the probability generating function is

$$G(s)=E[s^X]=\sum_k P(X=k)s^k.$$

The coefficient of $s^k$ is the probability that $X=k$. The function packages the whole distribution into one expression, and evaluating it at $s=0$ returns $P(X=0)$.

The radius of convergence is at least one because the probabilities sum to one. Inside that radius the series can be differentiated term by term.

## Derivatives and moments

Differentiating once and setting $s=1$ gives the mean:

$$G'(1)=E[X].$$

Differentiating twice gives the second factorial moment, so the variance follows from $G''(1)+G'(1)-G'(1)^2$. Higher derivatives give higher factorial moments.

For a Bernoulli variable with success probability $p$, $G(s)=1-p+ps$. For a Poisson variable with rate $\lambda$, $G(s)=e^{\lambda(s-1)}$. These forms are often easier to manipulate than the corresponding sums.

## Sums of independent counts

If $X$ and $Y$ are independent, the generating function of $X+Y$ is the product:

$$G_{X+Y}(s)=G_X(s)G_Y(s).$$

That product rule is the main reason to use generating functions. It turns convolution of distributions into multiplication of ordinary functions, and it proves that independent Poisson variables add by adding their rates.

The same idea applies to a random sum, where the number of terms is itself random, provided the terms and the count are independent.

## Theorem (probability generating functions)

For a nonnegative integer-valued $X$, let $G(s)=E[s^X]=\sum_{k\ge0}P(X=k)s^k$. Then
$$G'(1)=E[X],\qquad G''(1)=E[X(X-1)],\qquad \operatorname{Var}(X)=G''(1)+G'(1)-G'(1)^2,$$
and for independent $X,Y$, $G_{X+Y}=G_XG_Y$.

## Proof

Differentiate the power series term by term inside its radius of convergence:
$$G'(s)=\sum_{k\ge1}k\,P(X=k)s^{k-1},\qquad G''(s)=\sum_{k\ge2}k(k-1)P(X=k)s^{k-2}.$$
Setting $s=1$ gives the two factorial moments. Since $E[X^2]=E[X(X-1)]+E[X]$, the variance formula follows. For independence,
$$E[s^{X+Y}]=E[s^Xs^Y]=E[s^X]E[s^Y],$$
because $s^X$ and $s^Y$ are independent functions of independent variables. Uniqueness of the power series identifies the distribution from its generating function.

## Worked example

Let $X$ be Poisson with mean $3$. Find its mean and variance from $G(s)=e^{3(s-1)}$.

**Step 1.** $G'(s)=3e^{3(s-1)}$, so $G'(1)=3$.

**Step 2.** $G''(s)=9e^{3(s-1)}$, so $G''(1)=9$.

**Step 3.** $\operatorname{Var}(X)=9+3-9=3$.

**Answer.** mean 3 and variance 3, as expected for a Poisson variable.

**Check.** The Poisson has equal mean and variance, and the computation reproduces that: $G''(1)-G'(1)^2=9-9=0$, so all of the variance comes from the $G'(1)$ term.

### Common mistake

reading $G''(1)$ as $E[X^2]$. It is the factorial moment $E[X(X-1)]$; for this Poisson, $E[X^2]$ is $12$, not $9$.
