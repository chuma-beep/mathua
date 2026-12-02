# Second-Order Taylor Approximation

**Second-order Taylor approximation:** At a point $p$, the quadratic model of $f$ is
$$ f(p + d) \approx f(p) + \nabla f(p)\cdot d + \frac12 d^T H_f(p) d, $$
where $d = (dx, dy)$ and $H$ is the Hessian of second partial derivatives. The first two terms are the tangent plane; the last adds curvature.

## From the tangent plane to a quadratic model

The gradient gives the linear term and the Hessian gives the quadratic correction. In components, the correction is $\frac12(f_{xx} dx^2 + 2 f_{xy} dx\,dy + f_{yy} dy^2)$. At a critical point the gradient vanishes, so the Hessian alone decides whether the point is a minimum, a maximum or a saddle.

## Worked: a quadratic expansion

1. At the expansion point, $f = 5$, $f_x = 2$, $f_y = 4$, $f_{xx} = 2$, $f_{xy} = 0$ and $f_{yy} = 2$.
2. For $dx = dy = 0.1$, the linear term is $0.2 + 0.4 = 0.6$.
3. The Hessian term is $\frac12(0.02 + 0 + 0.02) = 0.02$, so the model gives 5.62.

## The Hessian decides the shape

The approximation is exact for a quadratic function; for a general smooth function it is the best quadratic fit at the point. Its error is of third order in the step, so it is reliable only for small $d$. Definiteness of the Hessian classifies the critical point: positive definite is a local minimum, negative definite a local maximum, indefinite a saddle.

## Theorem (second-order Taylor formula)

If $f$ has continuous second partials near $a$, then for $h=(h_1,h_2)$,
$$f(a+h)=f(a)+\nabla f(a)\cdot h+\tfrac12 h^{T}H(a)h+o(|h|^2),$$
where $H=\begin{pmatrix}f_{xx}&f_{xy}\\f_{xy}&f_{yy}\end{pmatrix}$ is the Hessian.

## Proof

Restrict $f$ to the segment $t\mapsto a+th$ and apply the one-variable Taylor theorem with remainder:
$$g(t)=f(a+th),\qquad g(1)=g(0)+g'(0)+\tfrac12g''(\theta),$$
with $0<\theta<1$. The chain rule gives $g'(0)=\nabla f(a)\cdot h$ and $g''(t)=h^{T}H(a+th)h$; by continuity of the second partials $h^{T}H(a+th)h=h^{T}H(a)h+o(|h|^2)$ uniformly for $t\in[0,1]$, which yields the stated expansion.

## Worked example

Expand $f(x,y)=e^x\cos y$ at the origin.

**Step 1.** $f(0,0)=1$; $f_x=e^x\cos y$ gives $1$; $f_y=-e^x\sin y$ gives $0$.

**Step 2.** $f_{xx}=e^x\cos y=1$, $f_{xy}=-e^x\sin y=0$, $f_{yy}=-e^x\cos y=-1$.

**Step 3.** So $f(x,y)\approx1+x+\tfrac12(x^2-y^2)$.

**Step 4.** At $(0.1,0.1)$ this gives $1.1+\tfrac12(0.01-0.01)=1.1$.

**Answer.** $f\approx1+x+\tfrac12x^2-\tfrac12y^2$ near the origin.

**Check.** The true value is $e^{0.1}\cos0.1=1.10517\cdot0.995004=1.09965$, and the cubic terms, of size about $10^{-3}/6$, explain the $0.00035$ gap.

### Common mistake

Dropping the cross term. For $f=xy$ the Hessian is $\begin{pmatrix}0&1\\1&0\end{pmatrix}$, so the quadratic part is $h_1h_2$, not zero; the mixed partial carries real curvature along the diagonal.
