# Feature selection

## Why select features

Feature selection removes inputs that add noise, cost or redundancy. A smaller feature set can improve generalization, reduce measurement cost and make a model easier to explain.

Filter methods rank features by a statistic computed without a model. Wrapper methods repeatedly train a model on candidate subsets. Embedded methods select features as part of fitting, as the lasso does through its penalty.

## Searching subsets

The number of subsets of d features is 2 to the power d, so exhaustive search becomes impractical quickly. Forward selection adds one feature at a time, and backward elimination removes one at a time.

The number of distinct pairs among d features is d times d minus one divided by two, which is the cost of building a full pairwise correlation ranking.

## Collinearity

The variance inflation factor measures how much the variance of an estimated coefficient grows because a feature is linearly related to the others. It equals one divided by one minus the squared multiple correlation of that feature against the rest.

Values near one indicate little collinearity, while large values signal that the coefficient is poorly determined and that the feature may be redundant.

## Theorem (feature selection reduces variance at the cost of bias)

Filter methods rank features by a univariate statistic such as correlation or mutual information; wrapper methods evaluate subsets by cross-validated performance; embedded methods select during fitting, as the lasso does by driving coefficients to zero.

## Proof

A filter ignores interactions, so it can miss a feature that is useless alone but informative in combination, while a wrapper captures interactions at the cost of repeated fits. Embedded selection is a compromise: the penalty makes the objective non-differentiable at zero, so coefficients are set exactly to zero, and the selection is part of the optimisation rather than a separate search.

## Worked example

**Step 1.** 500 features, 40 samples; a filter keeps the 20 with the largest absolute correlation with the target.
**Step 2.** Cross-validated accuracy rises from $0.62$ with all features to $0.71$ with 20.
**Step 3.** Keeping 100 features gives $0.68$, and keeping 5 gives $0.55$.

**Answer.** 20 features is best, at $0.71$.

**Check.** The curve is a bias-variance trade: too few features underfit, too many add noise, and the minimum is interior.

### Common mistake

selecting features on the full dataset and then cross-validating on it; the selection has already seen the validation labels, so the score is optimistic.
