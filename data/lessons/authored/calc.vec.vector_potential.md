# Vector potentials

A vector potential is a vector field whose curl is a prescribed field. It exists when the prescribed field is divergence-free and the domain has no obstruction.

## Finding a potential

For a constant field pointing along z, a potential can point along y with a linearly growing component. The curl of that potential returns the constant field. The choice is not unique.

## Verifying the curl

Compute the curl of the proposed potential and compare each component with the prescribed field. For A equal to (0,c x,0), the z-component of the curl is c. The x and y components vanish.

## Gauge freedom

Adding the gradient of any scalar function to a vector potential leaves its curl unchanged. The new potential describes the same field. This freedom is the gauge freedom of the potential.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (divergence-free fields have a vector potential)

Let $U \subseteq \mathbb{R}^3$ be simply connected and let $B$ be a smooth field on $U$ with $\nabla \cdot B = 0$. Then there is a smooth field $A$ with $\nabla \times A = B$.

## Proof

Identify $B = (B_1,B_2,B_3)$ with the $2$-form $\beta = B_1\, dy\wedge dz + B_2\, dz\wedge dx + B_3\, dx\wedge dy$. A computation gives $d\beta = (\nabla \cdot B)\, dx\wedge dy\wedge dz$, so $\nabla\cdot B = 0$ is exactly $d\beta = 0$. By the Poincaré lemma on the simply connected $U$, $\beta = d\alpha$ for some $1$-form $\alpha = A_1 dx + A_2 dy + A_3 dz$. Computing $d\alpha$ and comparing coefficients against $\beta$ gives $\nabla \times A = B$.

## Worked example

Take $B = (y, z, x)$ and $A = \left(\tfrac{z^2}{2},\ \tfrac{x^2}{2} - yz,\ 0\right)$.

**Step 1.** Check $\nabla\cdot B = \partial_x y + \partial_y z + \partial_z x = 0$, so the hypotheses hold on $\mathbb{R}^3$.

**Step 2.** Compute the first curl component: $\partial_y A_3 - \partial_z A_2 = 0 - (-y) = y$.

**Step 3.** Second component: $\partial_z A_1 - \partial_x A_3 = z - 0 = z$. Third: $\partial_x A_2 - \partial_y A_1 = x - 0 = x$.

**Answer.** $\nabla\times A = (y,z,x) = B$.

**Check.** Add any gradient: $A + \nabla\chi$ has the same curl because $\nabla\times\nabla\chi = 0$. With $\chi = xyz$, the new potential $\left(\tfrac{z^2}{2} + yz,\ \tfrac{x^2}{2} - yz + xz,\ xy\right)$ still has curl $B$.

### Common mistake

Assuming a vector potential always exists. On $\mathbb{R}^3 \setminus \{0\}$ the field $B = (x,y,z)/r^3$ is divergence-free but has flux $4\pi$ through the unit sphere, so no global $A$ can exist: a curl field has zero flux through every closed surface.
