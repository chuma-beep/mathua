# Vector Fields

## A Vector at Every Point

A vector field assigns a vector to each point of a region. In two dimensions it can be written \(\mathbf F(x,y)=\langle P(x,y),Q(x,y)\rangle\), and in three dimensions it has a third component \(R(x,y,z)\). The components are ordinary functions, so a field can be evaluated at a point by substituting the coordinates into each component.

A vector field can be visualised by drawing short arrows at many points. The arrows show direction and relative magnitude, but they do not show the absolute magnitude unless a scale is given. Fields that point away from a source, circulate around an axis, or stay parallel are the basic patterns to recognise.

## Divergence and Curl

Divergence measures the local expansion of a field. In three dimensions it is the sum \(P_x+Q_y+R_z\) of the partial derivatives of the components. A positive divergence means the field spreads out, while negative divergence means it converges. For a linear field such as \(\langle ax,by,cz\rangle\), the divergence is the constant \(a+b+c\).

Curl measures local rotation. It is the vector of differences of partial derivatives, and for \(\mathbf F=\langle ay,bz,cx\rangle\) it equals \(\langle -b,-c,-a\rangle\). A field with zero curl is called irrotational. Divergence and curl are independent pieces of information: a field can expand without rotating, rotate without expanding, or do both.

## Evaluating a Field

To evaluate a field, substitute the point into every component. For \(\mathbf F=\langle ay,bz,cx\rangle\) at \((x_0,y_0,z_0)\), the first component is \(ay_0\), the second is \(bz_0\) and the third is \(cx_0\). The result is a single vector, not a scalar, so keep the three components separate in the answer.

The same field can be used to ask for a component, a magnitude or a directional derivative. Read the question carefully: a component is one number, a magnitude is a square root, and a divergence or curl is a different combination of derivatives. Checking which operation is requested is the main defence against answering the wrong question.

## Theorem (vector fields, divergence and curl in the plane)

A vector field on a region $D \subset \mathbb{R}^2$ assigns to each point $(x,y)$ a vector $F(x,y) = (P(x,y), Q(x,y))$. Its divergence is $\operatorname{div} F = P_x + Q_y$ and its scalar curl is $\operatorname{curl} F = Q_x - P_y$. A field is a gradient field on a simply connected domain exactly when $Q_x = P_y$ there.

## Proof

The gradient condition is necessity of $P = f_x$, $Q = f_y$ plus equality of mixed partials (Clairaut). Sufficiency is the path-independence argument: if $Q_x = P_y$ on a simply connected region, the line integral over any closed curve vanishes by Green's theorem, so the integral between two points depends only on the endpoints and defines a potential $f$ with $\nabla f = F$.

## Worked example

Take $F(x,y) = (-y,\ x)$, the rotation field, and compute its divergence and scalar curl.

**Step 1.** $P = -y$ so $P_x = 0$; $Q = x$ so $Q_y = 0$.

**Step 2.** Therefore $\operatorname{div} F = 0$: the field is incompressible, and a small square neither gains nor loses area as it is carried along.

**Step 3.** $Q_x = 1$ and $P_y = -1$, so $\operatorname{curl} F = 1 - (-1) = 2$.

**Step 4.** The circulation around the unit circle is $\oint F \cdot dr = \int_0^{2\pi} (-\sin t,\ \cos t)\cdot(-\sin t,\ \cos t)\,dt = 2\pi$, which equals $2$ times the enclosed area $\pi$, matching Green's theorem.

**Answer.** $\operatorname{div} F = 0$, $\operatorname{curl} F = 2$, circulation $2\pi$.

**Check.** The streamlines satisfy $dx/(-y) = dy/x$, that is $x\,dx + y\,dy = 0$, so $x^2 + y^2$ is constant: the field circulates on circles, consistent with zero divergence and nonzero curl.

### Common mistake

Confusing a vector field with a vector-valued function of one variable. A field is defined on points of the plane, so $F(1,2)$ is meaningful and $F'(t)$ is not; the derivatives that make sense are the partial derivatives collected into divergence and curl.
