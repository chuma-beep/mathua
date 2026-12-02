# Variance explained by a component

## Eigenvalues as variances

Principal-component analysis finds the directions in which the data varies most. The eigenvalue of a component is the variance of the data along it, so the components can be ranked by how much of the data's spread each one accounts for.

With eigenvalues of 12 and 4, the first component explains 12 over 16, which is 75 percent of the total.

## The share of the total

A component's share of the variance is its eigenvalue divided by the sum of them all. The shares add to one across the components, which is why they are a partition of the total spread rather than independent numbers.

That partition is what makes the analysis useful for compression: a few components with large shares summarise the data, and the rest can be dropped.

## Choosing how many components

The usual rule is to keep enough components to reach a chosen share of the variance, such as 90 percent. The rule is a convention rather than a theorem, and the right number depends on whether the components are being used for compression, for visualisation or as the input to another model.

Dropping components always loses something, and the share of the variance is how much: it is the size of what was thrown away rather than a measure of what is left.

## Theorem (explained variance is the eigenvalue ratio)

For data with covariance $\Sigma$ and eigenvalues $\lambda_1\ge\cdots\ge\lambda_d$, the fraction of variance captured by the first $k$ principal components is $\sum_{i\le k}\lambda_i/\sum_i\lambda_i$, and the reconstruction error using $k$ components is the sum of the remaining eigenvalues.

## Proof

The total variance is the trace of $\Sigma$, which equals the sum of the eigenvalues. Projecting onto the span of the first $k$ eigenvectors leaves the residual variance $\sum_{i>k}\lambda_i$, since the covariance in the orthogonal complement is diagonal with those eigenvalues. Hence the explained fraction is the stated ratio and the error is the complementary sum.

## Worked example

**Step 1.** Covariance eigenvalues $4,1,0.5,0.5$.
**Step 2.** Total $6$; the first component explains $4/6=66.7\%$.
**Step 3.** The first two explain $5/6=83.3\%$.

**Answer.** $66.7\%$ for one component, $83.3\%$ for two.

**Check.** Keeping two components leaves reconstruction variance $1$, which is the fourth eigenvalue plus the third, matching the complementary sum.

### Common mistake

choosing the number of components by a fixed threshold such as $95\%$ on data with a very different scale; the threshold is a modelling choice, not a property of PCA.
