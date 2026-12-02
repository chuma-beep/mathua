# One-Way ANOVA

**One-way ANOVA:** Compare the means of $k$ groups by splitting the total variation into a between-group part and a within-group part. The test statistic is $F = \mathrm{MSB}/\mathrm{MSW}$, where each mean square is a sum of squares divided by its degrees of freedom.

## Comparing several means at once

Running many pairwise t tests inflates the chance of a false positive. ANOVA asks one question instead: is the variation between group means larger than the variation inside the groups? If the groups are all draws from the same population, both mean squares estimate the same variance and F is near 1.

## Worked: three groups

1. Groups 1, 3; 3, 5; 5, 7 have means 2, 4, 6 and grand mean 4.
2. Between: $2(2-4)^2 + 2(4-4)^2 + 2(6-4)^2 = 16$ on 2 degrees of freedom, so MSB = 8.
3. Within: each group contributes 2, so SSW = 6 on 3 degrees of freedom, MSW = 2, and $F = 8/2 = 4$.

## The F ratio

F near 1 means the between-group spread is what chance alone would produce; large F means the group means are farther apart than the within-group noise explains. The F distribution depends on both degrees of freedom, $k - 1$ and $N - k$. A significant F says at least one mean differs, not which one, so follow-up comparisons are needed.

## Derivation of the F ratio

Write the observation in group $i$ as $y_{ij}$, with group mean $\bar{y}_i$ and grand mean $\bar{y}$. The total sum of squares splits as

$$\sum_{i,j}(y_{ij} - \bar{y})^2 = \sum_i n_i(\bar{y}_i - \bar{y})^2 + \sum_{i,j}(y_{ij} - \bar{y}_i)^2.$$

The cross term vanishes because $\sum_j (y_{ij} - \bar{y}_i) = 0$ inside each group. The first term is the between-group sum of squares $SSB$, the second the within-group sum $SSW$, and $SST = SSB + SSW$.

The degrees of freedom are $k - 1$ for $SSB$, because the $k$ group means satisfy one constraint through the grand mean, and $N - k$ for $SSW$, because each group loses one degree of freedom to its own mean. The mean squares are $MSB = SSB/(k-1)$ and $MSW = SSW/(N-k)$.

Under the model $y_{ij} = \mu + \tau_i + \varepsilon_{ij}$ with independent $N(0,\sigma^2)$ errors,

$$E[MSW] = \sigma^2, \qquad E[MSB] = \sigma^2 + \frac{1}{k-1}\sum_i n_i\tau_i^2.$$

So $MSW$ always estimates the noise variance, while $MSB$ estimates it plus a term that is zero exactly when all group effects are zero. Their ratio

$$F = \frac{MSB}{MSW}$$

is therefore near $1$ under the null and larger when the group means differ. Under normality and the null hypothesis the ratio has an F distribution with $k-1$ and $N-k$ degrees of freedom, because it is a ratio of two independent chi-square variables each divided by its degrees of freedom.

A significant F rejects the hypothesis that all means are equal. It does not say which pairs differ, so it is followed by planned contrasts or a multiple-comparison procedure. The test assumes independent observations, normal errors and equal variances; the Welch correction relaxes the last one, and the Kruskal-Wallis test replaces the normality assumption with ranks.
