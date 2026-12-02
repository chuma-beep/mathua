# Joint Densities

**Joint density:** a nonnegative function $f(x, y)$ whose integral over a region gives the probability that the pair lies in that region, and which integrates to one over the whole plane.

## Density over a region

When a pair has a joint density $f$, the probability that $(X, Y)$ falls in a region $A$ is the double integral of $f$ over $A$. The density must be nonnegative and integrate to one. A point has probability zero, so probabilities are always attached to areas, and the density is the local mass per unit area.

## Worked: the uniform rectangle

A pair uniform on the rectangle from zero to four in $x$ and zero to five in $y$ has density one twentieth throughout the rectangle. The probability that $X$ is at most two and $Y$ at most three is $(2/4)(3/5) = 0.3$, the area fraction of the sub-rectangle. For a uniform pair the answer is always a ratio of areas.

## Independence and the product

A uniform rectangle has independent coordinates, and more generally a joint density factors as the product of the two marginal densities exactly when the variables are independent. When the rectangle is tilted, or the density does not separate, the coordinates are dependent. The factorisation is the density version of the product rule for independent events.

## Theorem (Joint densities integrate probabilities)

Let \((X,Y)\) have joint density \(f\). For every Borel set \(A\subseteq\mathbb{R}^2\),
\[
P\big((X,Y)\in A\big)=\iint_A f(x,y)\,dx\,dy .
\]
In particular \(f\ge0\) and \(\iint_{\mathbb{R}^2}f=1\). The density itself is not a probability and may exceed one on a small region.

## Proof

The joint distribution function is
\[
F(x,y)=P(X\le x,\ Y\le y)=\int_{-\infty}^x\int_{-\infty}^y f(u,v)\,dv\,du .
\]
For a rectangle \(A=(x_1,x_2]\times(y_1,y_2]\), inclusion-exclusion gives
\[
P(A)=F(x_2,y_2)-F(x_1,y_2)-F(x_2,y_1)+F(x_1,y_1)
=\int_{x_1}^{x_2}\int_{y_1}^{y_2}f(u,v)\,dv\,du .
\]
The indicator of any Borel set is approximated from above and below by finite unions of such rectangles, and monotone convergence extends the identity to all Borel \(A\). Taking \(A=\mathbb{R}^2\) gives total mass one, and taking \(A\) where \(f<0\) would give a negative probability, so \(f\ge0\) almost everywhere.

### Common mistake

A joint density can be larger than one. The uniform density on the unit square equals one everywhere, and the density of a pair concentrated on a small square of side \(0.1\) is \(100\) there. Probability is the integral over an area, not the height of the density.
