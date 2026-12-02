# Synthetic minority oversampling

SMOTE creates synthetic minority examples by interpolating between a minority point and one of its nearest minority neighbours.

## The synthetic point

Choose a minority point and one of its k nearest minority neighbours. Pick a random interpolation weight between zero and one. The synthetic point is the weighted average of the two coordinates.

## Neighbour count

The parameter k limits the neighbours considered for each minority point. A larger k gives more variety but may cross a class boundary. The count is part of the algorithm's configuration.

## Class balance

Each synthetic example increases the minority count by one. The new total is the original count plus the number created. SMOTE changes the class ratio without collecting new data.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (SMOTE interpolates between minority neighbours)

SMOTE creates a synthetic minority point as $x_{\text{new}}=x_i+\lambda(x_{zi}-x_i)$ with $\lambda\sim U(0,1)$ and $x_{zi}$ a randomly chosen minority neighbour of $x_i$; the synthetic points lie on segments between real minority points, thickening the minority region rather than duplicating it.

## Proof

Sampling $\lambda$ uniformly on the segment gives a point whose distribution is supported on the convex hull of the minority neighbourhood, so it fills the region between existing points. Duplication would place mass exactly on the observed points and leave the decision boundary unchanged; interpolation extends the region and forces the classifier to place the boundary further out.

## Worked example

**Step 1.** $x_i=(0,0)$ with neighbour $x_{zi}=(2,2)$, $\lambda=0.25$.
**Step 2.** $x_{\text{new}}=(0.5,0.5)$.
**Step 3.** Repeating with different $\lambda$ spreads points along the diagonal.

**Answer.** $(0.5,0.5)$, a new point inside the minority region.

**Check.** The synthetic point is a convex combination, so it never leaves the segment and cannot appear in the majority region from this pair alone.

### Common mistake

applying SMOTE to a minority class with very few points; the neighbours are then unrepresentative and the synthetic points amplify noise.
