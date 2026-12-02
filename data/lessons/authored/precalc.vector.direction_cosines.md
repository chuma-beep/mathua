# Direction cosines

The direction cosines of a vector are its components divided by its length. Their squares sum to one.

## The direction-cosine formula

For a vector with components a, b and c, the cosine with the x-axis is a divided by the length. The other two cosines use b and c. Each cosine is between minus one and one.

## The identity

Squaring the three cosines and adding gives one. This is the three-dimensional Pythagorean identity. It is a quick check on a normalized direction.

## Recovering a component

A component is the length times the corresponding direction cosine. Given the length and one cosine, the component follows by multiplication. The sign of the cosine fixes the direction.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (direction cosines lie on a sphere)

If $\alpha,\beta,\gamma$ are the angles a nonzero vector $\mathbf v=(a,b,c)$ makes with the coordinate axes, then
$$\cos\alpha=\frac{a}{|\mathbf v|},\quad \cos\beta=\frac{b}{|\mathbf v|},\quad \cos\gamma=\frac{c}{|\mathbf v|},\qquad \cos^2\alpha+\cos^2\beta+\cos^2\gamma=1 .$$

## Proof

Each cosine is a dot product with a unit basis vector divided by $|\mathbf v|$: $\cos\alpha=(\mathbf v\cdot\mathbf i)/|\mathbf v|=a/|\mathbf v|$. Squaring and adding gives $(a^2+b^2+c^2)/|\mathbf v|^2=1$.

## Worked example

Take $\mathbf v=(1,2,2)$.

**Step 1.** Magnitude: $\sqrt{1+4+4}=3$.

**Step 2.** Cosines: $1/3$, $2/3$, $2/3$.

**Step 3.** Check the identity: $\frac19+\frac49+\frac49=1$.

**Answer.** $\alpha\approx70.5^\circ$, $\beta=\gamma\approx48.2^\circ$.

**Check.** Equal $y$ and $z$ components force equal $\beta$ and $\gamma$, and all three squares sum to one.

### Common mistake

Taking the components themselves as cosines ignores the length; only the ratios $a/|\mathbf v|$ are cosines.
