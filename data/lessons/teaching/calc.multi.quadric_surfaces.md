# Quadric Surfaces

## Ellipsoids and Spheres

An ellipsoid is the three-dimensional analogue of an ellipse. In standard position its equation is \(x^2/a^2+y^2/b^2+z^2/c^2=1\), and all three coordinates appear squared with positive coefficients. When the three denominators are equal the surface is a sphere, so a sphere is a special ellipsoid rather than a separate family. The intercepts with the coordinate axes are at plus or minus \(a\), \(b\) and \(c\), which makes the standard form easy to sketch.

A level curve at a fixed value of \(z\) is an ellipse, and the same is true at a fixed value of \(x\) or \(y\). This is the quickest way to recognise an ellipsoid: every slice by a coordinate plane is a bounded ellipse. If one denominator differs, the cross sections are still ellipses but their aspect ratio changes with height.

## Hyperboloids and Cones

A hyperboloid of one sheet has one negative term, for example \(x^2+y^2-z^2=1\). Its horizontal slices are circles that grow without bound, and the surface is connected, narrowing to a waist at \(z=0\). A hyperboloid of two sheets has two negative terms, and its slices split into two separate pieces when the remaining coordinate is small. The sign pattern in the equation is enough to tell the two cases apart.

A cone such as \(x^2+y^2=z^2\) sits between the hyperboloid families. Every slice by a plane \(z=k\) is a circle whose radius grows linearly with the height, and the vertex is the single point where all three coordinates vanish. The cone is often written as the limiting case of a hyperboloid as the constant on the right-hand side goes to zero.

## Paraboloids and Saddles

An elliptic paraboloid has the form \(z=x^2+y^2\), with only one variable raised to the first power. Its horizontal slices are circles or ellipses, and the surface opens along a single axis. A hyperbolic paraboloid has the form \(z=x^2-y^2\), whose horizontal slices are hyperbolas and whose vertical slices alternate between upward and downward parabolas. The hyperbolic paraboloid is the saddle surface that appears in multivariable optimisation.

To classify a quadric surface, first count the negative signs and the squared terms, then check whether every coordinate-plane slice is bounded. Ellipsoids are bounded in all directions, paraboloids are bounded in two directions, and hyperboloids and cones are unbounded. A quick table of sign patterns and slice types is more reliable than memorising every equation separately.

## Theorem (classification of quadric surfaces)

Every surface $q(x)=1$ with $q$ a nondegenerate quadratic form in three variables can be put, by an orthogonal change of coordinates and a rescaling, into one of the forms
$$\frac{X^2}{a^2}+\frac{Y^2}{b^2}+\frac{Z^2}{c^2}=1 \quad(\text{ellipsoid}),$$
$$\frac{X^2}{a^2}+\frac{Y^2}{b^2}-\frac{Z^2}{c^2}=1 \quad(\text{one-sheet hyperboloid}),$$
$$\frac{X^2}{a^2}+\frac{Y^2}{b^2}-\frac{Z^2}{c^2}=-1 \quad(\text{two-sheet hyperboloid}),$$
$$\frac{X^2}{a^2}+\frac{Y^2}{b^2}=Z \quad(\text{elliptic paraboloid}),\qquad \frac{X^2}{a^2}-\frac{Y^2}{b^2}=Z \quad(\text{hyperbolic paraboloid}).$$

## Proof

A real symmetric matrix is orthogonally diagonalisable, so there is an orthonormal basis in which $q=\lambda_1X^2+\lambda_2Y^2+\lambda_3Z^2$. Nondegeneracy means no $\lambda_i$ is zero. Rescaling each axis by $1/\sqrt{|\lambda_i|}$ makes the coefficients $\pm1$. If all three signs agree the surface is bounded, giving an ellipsoid or the empty set. If exactly one sign differs, completing the square in the single-variable direction produces a hyperboloid of one or two sheets depending on the sign of the constant. If exactly one sign differs and the constant is zero, the surface is a cone. If exactly two signs agree and one coordinate enters linearly, the surface is an elliptic paraboloid; if the two signs differ, it is a hyperbolic paraboloid.

## Worked example

Classify $x^2+4xy+y^2=1$.

**Step 1.** The matrix is $\begin{pmatrix}1&2\\2&1\end{pmatrix}$; its eigenvalues solve $(1-\lambda)^2-4=0$, giving $\lambda=3$ and $\lambda=-1$.

**Step 2.** In the eigenbasis the equation is $3X^2-Y^2=1$, with eigenvectors $(1,1)/\sqrt2$ and $(1,-1)/\sqrt2$.

**Step 3.** One positive and one negative coefficient: the level set is a hyperbola in the plane, and in three variables, with the missing direction free, it is a hyperbolic cylinder $3X^2-Y^2=1$.

**Answer.** A hyperbolic cylinder whose rulings run along $(1,-1,0)$.

**Check.** On the line $y=-x$ the form is $x^2-4x^2+x^2=-2x^2<0$, so that direction never meets the surface; on $y=x$ it is $6x^2$, which reaches $1$ at $x=\pm1/\sqrt6$.

### Common mistake

Reading the coefficient of $xy$ as a squared term misclassifies the surface; the $xy$ term is off-diagonal and only the eigenvalues decide the type.
