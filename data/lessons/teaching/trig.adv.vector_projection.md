# Scalar Projection of a Vector

**Scalar projection:** the signed length of the shadow one vector casts on another, equal to the dot product divided by the length of the vector being projected onto.

## The shadow reading

The scalar projection of one vector onto another is the length of the component of the first along the direction of the second, with a sign that is negative when the two point more than ninety degrees apart. It is the dot product of the two vectors divided by the length of the second, which is the geometric meaning of the dot product: the product of the lengths times the cosine of the angle between them, divided by one length, leaves the other times the cosine.

## Computing it

With components, the dot product is the sum of the products of corresponding coordinates, and the length is the square root of the sum of the squares. For a target of three and four, the length is five, so the scalar projection is the combination three times the first coordinate plus four times the second, divided by five. The arithmetic is short and exact whenever the target is a Pythagorean pair and the coordinates are chosen to make the numerator divisible.

## Projection vector and uses

Multiplying the scalar projection by the unit vector in the direction of the target gives the vector projection, the actual shadow vector rather than its length. The difference between the original vector and its projection is perpendicular to the target, which is the decomposition into a component along the target and a component across it. This decomposition is the geometry behind work, where only the force along the displacement contributes, and behind the least-squares fit, where a residual is made perpendicular to a subspace.

## Theorem (Scalar and vector projection)

The scalar projection of $\mathbf{v}$ onto $\mathbf{u}$ is $\frac{\mathbf{u}\cdot\mathbf{v}}{\|\mathbf{u}\|}$, and the vector projection is $\frac{\mathbf{u}\cdot\mathbf{v}}{\|\mathbf{u}\|^2}\mathbf{u}$. The remainder $\mathbf{v}$ minus the projection is perpendicular to $\mathbf{u}$.

## Proof

Write $\mathbf{v}$ as a multiple $c\mathbf{u}$ plus a remainder perpendicular to $\mathbf{u}$. Taking the dot product with $\mathbf{u}$ kills the remainder and gives $c = (\mathbf{u}\cdot\mathbf{v})/\|\mathbf{u}\|^2$. The scalar projection is $|c|\|\mathbf{u}\|$, with the sign of $c$ indicating the direction, and the perpendicularity of the remainder follows by construction.

## Worked example

Project $(4,3)$ onto $(1,0)$ and onto $(1,1)$.

**Step 1.** Onto $(1,0)$: the scalar is $4$ and the vector is $(4,0)$.

**Step 2.** Onto $(1,1)$: the scalar is $7/\sqrt2$ and the vector is $\frac72(1,1) = (3.5,3.5)$.

**Step 3.** The remainders are $(0,3)$ and $(0.5,-0.5)$, both perpendicular to their projection directions.

**Answer.** The projections are $(4,0)$ and $(3.5,3.5)$.

**Check.** $(4,3)\cdot(1,0) = 4$ and the remainder $(0,3)$ has zero dot product with $(1,0)$, confirming orthogonality.

### Counterexample

The vector projection is not the scalar projection times the original vector, and the direction matters. Projecting onto $\mathbf{u}$ divides by $\|\mathbf{u}\|^2$, so a long direction vector yields a small coefficient but the same geometric projection. Using $\mathbf{v}$ instead of $\mathbf{u}$ in the formula gives a vector in the wrong direction entirely.
