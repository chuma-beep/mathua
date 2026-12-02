# The Chi-Square Goodness-of-Fit Test

**Goodness of fit:** Compare observed counts $O_i$ with the counts $E_i$ expected under a null model using $\chi^2 = \sum (O_i - E_i)^2/E_i$. Large values mean the observed counts stray far from the model, relative to the size of the expected counts.

## Comparing observed with expected counts

Each term squares a discrepancy and divides by the expected count, so a difference of 2 counts matters more when 10 were expected than when 1000 were. The statistic is nonnegative and is zero exactly when every observed count equals its expected count.

## Worked: three categories

1. Observed counts 12, 9, 9 against expected 10, 10, 10.
2. The terms are $4/10$, $1/10$ and $1/10$.
3. Summing gives $\chi^2 = 0.6$, a small value consistent with the null.

## Degrees of freedom

For $k$ categories the statistic has $k - 1$ degrees of freedom, because the counts must add to the fixed total. A larger statistic than the critical value for the chosen alpha rejects the null model. The test says the model fits poorly; it does not say which category is responsible, so inspect the largest terms.

## Derivation of the Pearson statistic

Suppose $N$ independent observations fall into $k$ categories with probabilities $p_1, \dots, p_k$ summing to $1$. The observed counts $(O_1, \dots, O_k)$ follow a multinomial distribution, with $E[O_i] = Np_i$ and $\operatorname{Var}(O_i) = Np_i(1-p_i)$.

Each standardised count

$$Z_i = \frac{O_i - Np_i}{\sqrt{Np_i}}$$

has mean zero and variance $1 - p_i$, and the counts are negatively correlated because they must sum to $N$. The vector of standardised counts lives in a $(k-1)$-dimensional subspace: the constraint $\sum_i O_i = N$ removes one dimension. A quadratic form in a $(k-1)$-dimensional standard normal vector has a chi-square distribution with $k-1$ degrees of freedom, and the Pearson statistic

$$X^2 = \sum_{i=1}^{k}\frac{(O_i - E_i)^2}{E_i}$$

is asymptotically that quadratic form, with $E_i = Np_i$ or $E_i = N\hat{p}_i$ when parameters are estimated.

Estimating $m$ parameters from the same data reduces the degrees of freedom by $m$, so a goodness-of-fit test for a fully specified model has $k - 1$ degrees of freedom, while a model with $m$ estimated parameters has $k - 1 - m$.

The approximation requires expected counts that are not too small, because the standardised counts are only approximately normal. A common rule is $E_i \ge 5$ for every category. The likelihood-ratio statistic

$$G^2 = 2\sum_i O_i \ln\frac{O_i}{E_i}$$

is asymptotically equivalent and often preferred for nested model comparisons, because differences of $G^2$ between nested models are additive.
