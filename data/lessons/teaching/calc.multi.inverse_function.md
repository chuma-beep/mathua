# The Inverse Function Theorem

**Inverse function theorem:** a map with a nonzero Jacobian determinant at a point is invertible on a neighbourhood of it, and the inverse is differentiable with the inverse Jacobian.

## The determinant condition

A map from the plane to itself is locally invertible near a point exactly when its Jacobian determinant is not zero there. The determinant measures the local area magnification of the map: if it is nonzero the map neither collapses a direction nor folds distinct directions together near the point, so it can be undone. The partial derivatives written as a matrix are the linear approximation of the map, and the determinant being nonzero is the condition that this approximation is invertible.

## The inverse and its derivative

The theorem says not only that a local inverse exists but also that it is differentiable, with Jacobian the matrix inverse of the original Jacobian at the corresponding point. This is the matrix version of the one-variable rule that the derivative of the inverse is the reciprocal of the derivative. The inverse matrix is computed by the usual adjugate formula divided by the determinant, so the inverse map's linear approximation is immediate once the original Jacobian is known.

## The polar map and friends

The map from polar to Cartesian coordinates has Jacobian determinant equal to the radius, so it is locally invertible away from the origin, where the determinant vanishes and the angle loses meaning. The same computation gives the area element of a polar integral, which is the absolute value of that determinant. The complex squaring map and change-of-variables formulas for multiple integrals are further instances, and each one is the determinant condition doing the work.

## Theorem (inverse function theorem, plane case)

Let $F:\mathbb{R}^2\to\mathbb{R}^2$ be continuously differentiable near $a$ with Jacobian determinant $\det DF(a)\neq0$. Then $F$ is locally invertible near $a$, the inverse is continuously differentiable, and
$$D(F^{-1})(F(a))=\big(DF(a)\big)^{-1}.$$

## Proof

A nonzero determinant means the linear map $DF(a)$ is invertible, so it is bijective with a bounded inverse. The contraction mapping principle applied to $x\mapsto x+DF(a)^{-1}(y-F(x))$ produces, for each $y$ near $F(a)$, a unique fixed point, which solves $F(x)=y$. Continuity of $DF$ keeps the derivative invertible nearby, and differentiating $F^{-1}(F(x))=x$ with the chain rule gives $D(F^{-1})(F(a))DF(a)=I$.

## Worked example

Let $u=x+y$ and $v=x-y$.

**Step 1.** The Jacobian is $\begin{pmatrix}1&1\\1&-1\end{pmatrix}$ with determinant $-2\neq0$ everywhere.

**Step 2.** Invert the linear system: adding gives $x=(u+v)/2$ and subtracting gives $y=(u-v)/2$.

**Step 3.** The inverse Jacobian is
$$\begin{pmatrix}\tfrac12&\tfrac12\\[2pt]\tfrac12&-\tfrac12\end{pmatrix},$$
which is indeed the inverse of the original matrix.

**Answer.** $(x,y)=\big((u+v)/2,(u-v)/2\big)$, and the map is a global bijection of the plane.

**Check.** Substituting back: $u+v=2x$ and $u-v=2y$, so both coordinates recover. The determinant product is $-2\cdot(-\tfrac12)=1$, as an inverse pair must give.

### Common mistake

Concluding global invertibility from a nonzero determinant. The map $(x,y)\mapsto(e^x\cos y,e^x\sin y)$ has determinant $e^{2x}\neq0$ yet is not injective, because $y$ and $y+2\pi$ give the same point.
