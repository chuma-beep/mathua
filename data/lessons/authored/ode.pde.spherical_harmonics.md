# Spherical harmonics

On the sphere the eigenfunctions of the Laplace-Beltrami operator are the spherical harmonics. Their degree and order index a finite-dimensional space whose size fixes how many independent patterns share one eigenvalue.

## Separation on the sphere

The spherical Laplacian separates into a polar equation and an azimuthal equation. The azimuthal equation is periodic, so its separation constant is an integer.

## Degree and order

The polar equation becomes Legendre's equation after a change of variable. Its regular solutions exist only when the separation constant has the form of a degree times the degree plus one, and the degree bounds the order.

## Degeneracy

For a fixed degree the order runs over a finite symmetric range. The number of independent harmonics of that degree is therefore fixed, and it grows linearly with the degree.

To check your understanding, write the spherical Laplacian, transform the polar equation and count the allowed orders.

The degeneracy count explains why a spherically symmetric problem produces multiplets rather than a single mode, a fact that reappears in the quantum theory of angular momentum.

## Theorem (separation in spherical coordinates)

Laplace's equation in $\mathbb R^3$ separates into radial and angular parts: $u=r^lY_{lm}(\theta,\phi)$ and $u=r^{-(l+1)}Y_{lm}$ are harmonic for every spherical harmonic $Y_{lm}$, with
$$Y_{lm}\ \text{solving}\ \Delta_{S^2}Y=-l(l+1)Y.$$
Hence the bounded harmonic functions in a ball are $\sum_{l,m}a_{lm}r^lY_{lm}$, and in the exterior of a ball the admissible powers are $r^{-(l+1)}$.

## Proof

Writing $\Delta=\frac1{r^2}\partial_r(r^2\partial_r)+\frac{1}{r^2}\Delta_{S^2}$ and inserting $u=R(r)Y(\theta,\phi)$ gives $\frac{(r^2R')'}{R}=-\frac{\Delta_{S^2}Y}{Y}=\text{const}$. The constant must be $l(l+1)$ for polynomially growing or decaying solutions, giving $R=r^{l}$ or $R=r^{-(l+1)}$; the angular equation is the eigenvalue problem for the Laplace–Beltrami operator on the sphere, whose eigenvalues are $-l(l+1)$ with multiplicity $2l+1$.

## Worked example

The $l=0$ solution.

**Step 1.** $l=0$ gives $R=1$ and $R=1/r$, with $Y_{00}$ constant.

**Step 2.** $u=1/r$ is harmonic away from the origin, the Newtonian potential of a point mass.

**Step 3.** Its flux through a sphere of radius $R$ is $-4\pi$, independent of $R$.

**Answer.** $u=1/r$; for a boundary datum with only the constant mode, the interior solution is that constant.

**Check.** $\Delta(1/r)=0$ for $r>0$ by direct differentiation, since $(r^2(1/r)')'=(r^2(-1/r^2))'=(-1)'=0$.

### Common mistake

Mixing the two radial powers: $r^{l}$ and $r^{-(l+1)}$ are the two independent solutions, and using $r^l$ outside a ball gives a solution that does not decay.
