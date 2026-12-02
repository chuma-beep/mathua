# Harmonic functions

A harmonic function has zero Laplacian. Harmonic functions satisfy the mean value property and the maximum principle and are the steady states of the heat equation.

## The Laplacian test

The Laplacian is the sum of the pure second partial derivatives. For a quadratic with coefficients a, b and c, it is twice their sum. The function is harmonic exactly when that sum is zero.

## Choosing a coefficient

In two dimensions, a x squared plus b y squared is harmonic when b equals negative a. In three dimensions the third coefficient is the negative sum of the other two. The condition is linear in the coefficients.

## Sums of harmonic functions

The Laplacian is linear, so the sum of two harmonic functions is harmonic. A constant multiple of a harmonic function is harmonic. These two facts generate a large family of examples.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (harmonic functions and analytic real parts)

A function $u$ of class $C^2$ on a domain $\Omega \subseteq \mathbb{R}^2$ is **harmonic** when $\Delta u = u_{xx} + u_{yy} = 0$ there. If $f = u + iv$ is analytic on $\Omega$, then both $u$ and $v$ are harmonic on $\Omega$.

## Proof

By Cauchy--Riemann, $u_x = v_y$ and $u_y = -v_x$. Differentiating again and using equality of mixed partials for $C^2$ functions,

$$u_{xx} + u_{yy} = (v_y)_x - (v_x)_y = v_{yx} - v_{xy} = 0.$$

The same computation with $u$ and $v$ interchanged gives $\Delta v = 0$. $\square$

## Worked example

Take $f(z) = z^2 = (x^2 - y^2) + 2xy\,i$, so $u = x^2 - y^2$ and $v = 2xy$.

**Step 1.** Compute the second derivatives of $u$: $u_{xx} = 2$ and $u_{yy} = -2$.

**Step 2.** Add them: $\Delta u = 2 - 2 = 0$.

**Step 3.** Compute those of $v$: $v_{xx} = 0$, $v_{yy} = 0$, so $\Delta v = 0$.

**Answer.** Both $u$ and $v$ are harmonic on the whole plane, and $u(1,0) = 1$ while $u(0,1) = -1$.

**Check.** Evaluate $u$ on the unit circle, $u = \cos 2\theta$, whose average is zero; that is consistent with $u(0,0) = 0$ and the mean value property.

### Common mistake

$x^2 + y^2$ looks like the same kind of polynomial, but $\Delta(x^2+y^2) = 4$, so it is not harmonic. The harmonic quadratic in two variables has one positive and one negative square term.
