# Evaluating a Laplace transform

## The transform of a power

The Laplace transform of a power of the variable is a factorial over a power of the transform variable. So the transform of the power turns an exponent into a factorial, and evaluating at a point turns the expression into a number.

The transform is defined by an integral, and for a power that integral evaluates in closed form.

## Evaluating at a point

Substituting a value of the transform variable is the last step, and choosing the value one makes the answer the factorial alone. The value must be positive for the transform to converge, which is a condition on the integral rather than on the substitution.

The transform is a function of a new variable, so evaluating it is not the same as transforming a number.

## Why the factorial appears

Integrating a power by parts repeatedly brings the exponent down one at a time until it reaches zero, and the product of the descending exponents is the factorial. The transform of the zeroth power is the base case, and the recursion is the reason the factorial shows up at all.

That is the same recursion the transform of a derivative inverts, which is why the transform turns a differential equation into an algebraic one.

## Theorem (the value at the centre is the boundary average)

If $u$ is harmonic in the disc of radius $R$ and continuous on its closure, then $u$ at the centre equals the mean of $u$ on the circle: $u(0)=\frac{1}{2\pi}\int_0^{2\pi}u(R,\theta)\,d\theta$. Consequently the harmonic function with boundary data $a_0+\sum(a_n\cos n\theta+b_n\sin n\theta)$ has value $a_0$ at the centre.

## Proof

By the mean value property, which follows from the divergence theorem applied to $\nabla u$ over a small disc: the flux through the circle is zero, so $r\mapsto\frac{1}{2\pi}\int u(r,\theta)d\theta$ has zero derivative and is constant, equal to its limit $u(0)$ as $r\to0$. The series form follows because every term with $n\ge1$ integrates to zero over a full period.

## Worked example

Let $u=1+\cos\theta$ on the unit circle.

**Step 1.** $a_0=1$, $a_1=1$, all other coefficients zero.

**Step 2.** The harmonic extension is $u(r,\theta)=1+r\cos\theta$.

**Step 3.** At the centre $u(0,0)=1$, and the boundary average is $\frac1{2\pi}\int(1+\cos\theta)d\theta=1$.

**Answer.** $u(0)=1$, and $u(r,\theta)=1+r\cos\theta$ in the disc.

**Check.** $\Delta u=0$ in polar form since $r\cos\theta=x$ is linear, and the trace on $r=1$ is $1+\cos\theta$.

### Common mistake

Averaging over an area instead of a circle, or keeping the $\cos\theta$ term in the centre value: it integrates to zero.
