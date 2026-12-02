# The dot product

## Multiplying two vectors to get a number

The product of two vectors could be another vector, and sometimes it is. The dot product is the other
choice: multiply the matching components and add, so
\(\langle a, b \rangle \cdot \langle c, d \rangle = ac + bd\), and the result is a single number.

For \(\langle 3, -2 \rangle\) and \(\langle 4, 5 \rangle\) it is \(12 - 10 = 2\). The number is the
whole output.

## What the sign says

The sign of the dot product reports how the two directions relate. Two vectors pointing broadly the
same way give a positive result, because both products are positive or they outweigh the negative
terms. Two pointing broadly apart give a negative one.

A dot product of zero is the sharp case: neither vector is zero, yet the number is, and the two are
perpendicular. The zero comes from the two products cancelling exactly, which is what a right angle
between the directions means in components.

## The angle behind the number

The dot product is also the product of the magnitudes times the cosine of the angle between the
vectors: \(\mathbf{u} \cdot \mathbf{v} = |\mathbf{u}||\mathbf{v}|\cos\theta\). That identity is why
it is useful, and the component formula is what makes it computable.

Reading it backwards gives the angle, and the perpendicular case falls out of it: if the cosine is
zero, the angle is \(90^{\circ}\). Nothing here needs the vectors to be drawn.

## Theorem (The dot product and the angle between vectors)

For $\mathbf{u}, \mathbf{v}$ in the plane, $\mathbf{u}\cdot\mathbf{v} = u_1v_1 + u_2v_2 = \|\mathbf{u}\|\|\mathbf{v}\|\cos\theta$, where $\theta$ is the angle between them. Hence the vectors are perpendicular exactly when the dot product vanishes.

## Proof

Apply the law of cosines to the triangle with sides $\mathbf{u}$, $\mathbf{v}$ and $\mathbf{u} - \mathbf{v}$. The squared length of the difference is $\|\mathbf{u}\|^2 + \|\mathbf{v}\|^2 - 2\|\mathbf{u}\|\|\mathbf{v}\|\cos\theta$, while expanding the components gives $\|\mathbf{u}\|^2 + \|\mathbf{v}\|^2 - 2(u_1v_1 + u_2v_2)$. Comparing gives the identity, and the vanishing criterion follows because the cosine is zero exactly at a right angle.

## Worked example

Find the angle between $(1,2)$ and $(3,-1)$.

**Step 1.** The dot product is $3 - 2 = 1$.

**Step 2.** The magnitudes are $\sqrt5$ and $\sqrt{10}$.

**Step 3.** $\cos\theta = 1/\sqrt{50} \approx 0.1414$, so $\theta \approx 81.87^\circ$.

**Answer.** The angle is about $81.9^\circ$.

**Check.** The dot product is small and positive, so the angle is slightly acute, consistent with the result just under $90^\circ$.

### Counterexample

A zero dot product means perpendicular vectors only in Euclidean geometry, and the cancellation can occur for nonzero vectors. In $(1,0)$ and $(0,1)$ the dot product is $0$ and the angle is right, as expected; but a computation that treats a zero dot product as a zero vector confuses the two cases. Perpendicularity is a relation between directions, not a statement about magnitudes.
