# The Jacobian as a change of measure

## The determinant of partials

Changing variables in several variables stretches area and volume, and the local stretch factor is the determinant of the matrix of partial derivatives, written \(\partial(x,y)/\partial(u,v)\).

Its absolute value converts an area element in one coordinate system into the area element in the other: \(dx\,dy = \left|\partial(x,y)/\partial(u,v)\right| du\,dv\).

## Polar coordinates

For \(x = r\cos\theta\) and \(y = r\sin\theta\) the partials are \(\cos\theta\), \(\sin\theta\), \(-r\sin\theta\) and \(r\cos\theta\), and the determinant is

\[r\left(\sin^2\theta + \cos^2\theta\right) = r.\]

So the factor is the radius itself, and evaluating it at \(r = 5\) gives 5. Away from the origin the factor is never zero, and at the origin the whole change of variables collapses the plane to a point.

## Why the factor appears

A small rectangle in \((r, \theta)\) space has sides \(dr\) and \(r\,d\theta\): the arc traced by a small angle grows with the radius, which is the geometry behind the algebraic factor \(r\).

The Jacobian is the general version of that observation. It is also what makes an integral computable in a coordinate system suited to the region, since the region's boundary can be constant in the new variables while the factor carries the distortion.

## Theorem (the Jacobian is the local area or volume factor)

Let $T:U\to\mathbb{R}^n$ be $C^1$ with Jacobian matrix $DT(u)$. Then for a small region $\Omega$ around $u$, $\operatorname{vol}(T(\Omega))\approx|\det DT(u)|\operatorname{vol}(\Omega)$, and for an integrable $g$,
$$\int_{T(\Omega)}g(y)\,dy=\int_\Omega g(T(u))\,|\det DT(u)|\,du .$$

## Proof

Expand $T(u+h)=T(u)+DT(u)h+o(|h|)$. The image of a small cube of side $h$ is, to first order, the parallelepiped spanned by the columns of $DT$ scaled by $h$, whose volume is $|\det DT|h^n$. Additivity over a partition and passage to the limit give the change-of-variables formula, with the determinant supplying the local volume distortion.

## Worked example

Let $T(u,v)=(u^2-v^2,\;2uv)$ and compute the area factor at $(1,1)$.

**Step 1.** The Jacobian is $\begin{pmatrix}2u&-2v\\2v&2u\end{pmatrix}$.

**Step 2.** Its determinant is $4u^2+4v^2=4(u^2+v^2)$.

**Step 3.** At $(1,1)$ this is $4\cdot2=8$.

**Step 4.** So a tiny square of area $0.01$ near $(1,1)$ maps to a region of area about $0.08$.

**Answer.** $|\det DT(1,1)|=8$.

**Check.** The map is $z\mapsto z^2$ in complex form, whose derivative $2z$ has modulus $2\sqrt2$ and squares to $8$; consistent.

### Common mistake

Using the determinant without its absolute value. A reflection has negative determinant but does not produce negative area.
