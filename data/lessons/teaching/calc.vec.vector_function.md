# Vector-Valued Functions

A vector-valued function assigns a vector to each value of a parameter. It describes a curve in the plane or in space.

## Parametrised curves

A vector-valued function has the form \(\mathbf r(t)=\langle x(t),y(t),z(t)\rangle\). Each component is an ordinary function of the parameter \(t\). The endpoint of the vector traces a curve as \(t\) varies.

For \(\mathbf r(t)=\langle 3\cos t,3\sin t,4t\rangle\), the x and y components trace a circle of radius 3 while the z component rises steadily. The result is a helix.

## Derivatives and velocity

Differentiate a vector-valued function component by component: \(\mathbf r'(t)=\langle x'(t),y'(t),z'(t)\rangle\). The derivative is the velocity vector, tangent to the curve at the point.

For \(\mathbf r(t)=\langle 3\cos t,3\sin t,4t\rangle\), the velocity is \(\langle -3\sin t,3\cos t,4\rangle\). At \(t=0\) the velocity is \(\langle 0,3,4\rangle\), which points upward and in the positive y direction.

## Speed and arc length

Speed is the magnitude of the velocity: \(\|\mathbf r'(t)\|\). For the helix above, speed is \(\sqrt{9\sin^2t+9\cos^2t+16}=\sqrt{25}=5\). The speed is constant even though the velocity direction changes.

Arc length from \(t=a\) to \(t=b\) is \(\int_a^b\|\mathbf r'(t)\|\,dt\). For constant speed 5 over an interval of length 2, the arc length is 10.

## Theorem (differentiation of vector functions)

If $r(t) = (x(t), y(t), z(t))$ and each component is differentiable at $t_0$, then $r$ is differentiable there and
$$r'(t_0) = (x'(t_0),\, y'(t_0),\, z'(t_0)).$$
Moreover $(f r)' = f' r + f r'$ for a scalar function $f$, and $r'(t_0)$ is tangent to the curve at $r(t_0)$.

## Proof

Write $r(t_0+h) - r(t_0) = (x(t_0+h)-x(t_0),\ y(t_0+h)-y(t_0),\ z(t_0+h)-z(t_0))$ and divide by $h$. Each component quotient tends to the corresponding derivative, and a vector converges exactly when its components do, so the limit is the componentwise derivative. The product rule follows the same way from the scalar product rule applied to each component. For tangency, the secant vector $[r(t_0+h)-r(t_0)]/h$ lies along the chord and tends to $r'(t_0)$, so the limiting direction is the tangent.

## Worked example

Let $r(t) = (t,\ t^2,\ t^3)$ and find the velocity, the acceleration and the speed at $t = 1$.

**Step 1.** Differentiate componentwise: $r'(t) = (1,\ 2t,\ 3t^2)$.

**Step 2.** Differentiate again: $r''(t) = (0,\ 2,\ 6t)$.

**Step 3.** Evaluate at $t = 1$: $r'(1) = (1,2,3)$ and $r''(1) = (0,2,6)$.

**Step 4.** The speed is $|r'(1)| = \sqrt{1+4+9} = \sqrt{14}$.

**Answer.** Velocity $(1,2,3)$, acceleration $(0,2,6)$, speed $\sqrt{14} \approx 3.742$.

**Check.** The tangent line at $t=1$ is $r(1) + s r'(1) = (1,1,1) + s(1,2,3)$; at $s = 0.1$ this gives $(1.1, 1.2, 1.3)$, and the curve at $t=1.1$ is $(1.1, 1.21, 1.331)$, which is $0.01$ and $0.031$ away in the second and third coordinates — the mismatch is second order in $s$, as a first-order tangent approximation requires.

### Common mistake

Differentiating only the first component, or treating $\int r(t)\,dt$ as a scalar. The integral of a vector function is also componentwise, and both operations act on every coordinate.
