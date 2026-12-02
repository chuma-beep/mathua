# The tangent plane and linear approximation

## The plane that matches the surface

The tangent plane to a surface at a point is the plane that matches the surface's value and both of its slopes there:

\[
z = f(a,b) + f_x(a,b)(x-a) + f_y(a,b)(y-b).
\]

It is the two-variable version of the tangent line, and its coefficients are the two partial derivatives because a plane has one slope in each direction.

## Linear approximation

Dropping the higher-order terms turns the tangent plane into an estimate: near the point, the change in the function is approximately the two partial derivatives times the two changes in the inputs.

That is how a small error in each input contributes to the error in the output, which is the same content as error propagation in one variable with a second input added.

## Where the approximation is exact

For a quadratic function the tangent plane's estimate is not an estimate at all: the second-order terms are exactly what the plane omits, and for a step of one unit those terms are constants that the formula happens to include.

Knowing when the approximation is good is the practical question, and the answer is that it is as good as the second derivatives are small over the step taken.

## Theorem (tangent plane to a graph)

If $f$ is differentiable at $a=(a_1,a_2)$, then the graph $z=f(x,y)$ has the tangent plane
$$z=f(a)+f_x(a)(x-a_1)+f_y(a)(y-a_2),$$
and the plane's normal vector is $(-f_x(a),-f_y(a),1)$.

## Proof

Differentiability at $a$ means
$$f(a+h)=f(a)+\nabla f(a)\cdot h+o(|h|).$$
The graph point $(a+h,f(a+h))$ therefore differs from $(a+h,\,f(a)+\nabla f(a)\cdot h)$ by $o(|h|)$ in the last coordinate, so the graph is approximated to first order by the affine function $z=f(a)+\nabla f(a)\cdot(x-a)$, whose graph is the stated plane. A normal is the coefficient vector of $z-f(a)-\nabla f(a)\cdot(x-a)=0$, namely $(-f_x,-f_y,1)$.

## Worked example

Let $f(x,y)=x^2y$ at $a=(1,2)$.

**Step 1.** $f(1,2)=2$.

**Step 2.** $f_x=2xy$, so $f_x(1,2)=4$; $f_y=x^2$, so $f_y(1,2)=1$.

**Step 3.** The plane is $z=2+4(x-1)+(y-2)=4x+y-4$.

**Step 4.** At $(1.01,2)$ the plane gives $4.04+2-4=2.04$.

**Answer.** $z=4x+y-4$, with normal $(-4,-1,1)$.

**Check.** Directly $f(1.01,2)=1.0201\cdot2=2.0402$, within $0.0002$ of the plane's value, and the error is quadratic in the $0.01$ step.

### Common mistake

Using the normal $(f_x,f_y,1)$ flips the plane's tilt. For $f=x^2y$ at $(1,2)$ that would give $z=2-4(x-1)-(y-2)$, which decreases where the surface rises.
