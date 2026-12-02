# Feature Scaling

**Standardization:** Replace a feature $x$ by $z = (x - \text{mean})/\text{sd}$, using the mean and standard deviation of the training data. The result has mean 0 and standard deviation 1, so features measured in different units become comparable.

## Standardization and the z-score

The z-score says how many standard deviations a value sits from the mean. It is affine, so it preserves the shape of the distribution; it does not make skewed data normal. Min-max scaling to the interval from 0 to 1 is an alternative when bounds matter more than the spread.

## Worked: standardizing three values

Take mean 4 and standard deviation 2.

1. $x = 10$ gives $(10 - 4)/2 = 3$.
2. $x = 4$ gives $(4 - 4)/2 = 0$.
3. $x = 2$ gives $(2 - 4)/2 = -1$.

## Why unscaled features distort distance

A distance such as the one kNN and k-means use sums squared differences across features. A feature measured in thousands then dominates one measured in tenths, so the model effectively ignores the small-scale feature. Fit the mean and standard deviation on the training split only; using the whole dataset leaks test information into the transform.

## Theorem (feature scaling must be fitted on training data only)

Standardisation replaces $x_j$ by $(x_j-\hat\mu_j)/\hat\sigma_j$ with statistics estimated from the training folds; applying statistics computed on the full dataset leaks information about the held-out values into training.

## Proof

The transformation is affine in the statistics, so a held-out value influences the training features through $\hat\mu$ and $\hat\sigma$. The effect is small for large samples but systematic, and it grows with the number of features and the imbalance between folds. Fitting the scaler inside each cross-validation fold removes the dependence entirely.

## Worked example

**Step 1.** Training mean 10, standard deviation 2; a test point at 14.
**Step 2.** Standardised with training statistics: $(14-10)/2=2$.
**Step 3.** Using full-data statistics with mean 10.5 and deviation 2.1 gives $1.667$, a different value.

**Answer.** the same point maps to $2$ or $1.667$ depending on where the statistics came from.

**Check.** The difference is $17\%$ here, which is enough to change a nearest-neighbour decision.

### Common mistake

fitting the scaler on the concatenated train and test sets; the test distribution then influences the training representation.
