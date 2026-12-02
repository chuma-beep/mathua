# The Law of Total Variance

**Law of total variance:** the total variance splits into the mean of the conditional variances plus the variance of the conditional means, $Var(X) = E[Var(X \mid Y)] + Var(E[X \mid Y])$.

## Variance within plus variance between

The first term is the variation left inside the slices, averaged over them, and the second is the variation of the slice centres. If the slices are internally spread out the first term is large; if their centres differ the second is. The two add because the cross term vanishes by the tower property.

## Worked: two equally likely groups

A variable $Y$ is equally likely to take either of its two values. Given $Y$, the conditional mean of $X$ is zero or two, and the conditional variance is one or three. The mean conditional variance is two, the variance of the means is $(0 - 2)^2/4 = 1$, and the total variance is three. Reading the two components separately shows where the spread comes from.

## Why the terms are the only ones

Expanding the variance as the second moment minus the square of the mean, and substituting the conditional versions, leaves exactly the two terms. The apparent cross term averages to zero because $E[X - E[X \mid Y] \mid Y]$ is zero inside each slice. Knowing the cancellation is why the identity holds without any extra assumption.

## Theorem (the law of total variance)

$\mathrm{Var}(X)=E\bigl[\mathrm{Var}(X\mid Y)\bigr]+\mathrm{Var}\bigl(E[X\mid Y]\bigr)$: the total spread splits into the average within-group spread and the spread of the group means.

## Proof

Write $X-\mu=(X-E[X\mid Y])+(E[X\mid Y]-\mu)$ with $\mu=E[X]$. The two summands are uncorrelated because the first has conditional mean zero given $Y$, so the variance of the sum is the sum of variances. The first variance is $E[\mathrm{Var}(X\mid Y)]$ by definition, and the second is $\mathrm{Var}(E[X\mid Y])$ since $E[E[X\mid Y]]=\mu$.

## Worked example

A die is rolled and $y$ coins are tossed. Find $\mathrm{Var}(X)$ for the number of heads.

**Step 1.** $\mathrm{Var}(X\mid Y=y)=y/4$.

**Step 2.** $E[Y/4]=3.5/4=0.875$.

**Step 3.** $\mathrm{Var}(E[X\mid Y])=\mathrm{Var}(Y/2)=2.9167/4=0.7292$.

**Step 4.** Total $0.875+0.7292=1.6042$.

**Answer.** $\mathrm{Var}(X)=1.6042$.

**Check.** The within-group part $0.875$ comes from the coin flips and the between-group part $0.7292$ from the varying number of coins; both are positive, as they must be.

### Common mistake

adding $\mathrm{Var}(X\mid Y)$ as a number. It is a random variable, and only its expectation enters the identity.
