# Separation in polar coordinates

In a disk the Laplacian separates into a radial equation and an angular eigenvalue problem. The angular problem is periodic, so its eigenvalues are squares of integers.

## The Laplacian in polar form

The radial part carries a first derivative divided by the radius and the angular part carries a second derivative divided by the radius squared. Multiplying by the radius squared clears the denominators.

## The angular problem

Separation produces a second-order equation for the angle with a negative separation constant. Periodicity over a full turn forces the constant to be a square of an integer.

## The radial solution

The radial equation is equidimensional, so its solutions are powers of the radius. Regularity at the centre removes the negative power and leaves the positive one.

To check your understanding, write the polar Laplacian, impose periodicity and write the radial equation.

Separation works because the disk has a symmetry, and the angular eigenvalues are quantised by that symmetry rather than by any boundary condition.

## Theorem (harmonic functions in polar form)

Writing $u(r,\theta)$ for a harmonic function gives $u_{rr}+\frac1r u_r+\frac1{r^2}u_{\theta\theta}=0$, whose single-valued solutions on the disc are $u=a_0+\sum_{n\ge1}r^n\bigl(a_n\cos n\theta+b_n\sin n\theta\bigr)$.

## Proof

Separation $u=R(r)\Theta(\theta)$ gives $r^2R''/R+rR'/R=-\Theta''/\Theta=n^2$, so $\Theta$ is $2\pi$-periodic of period $2\pi/n$, which forces $n$ to be a non-negative integer. The radial equation $r^2R''+rR'-n^2R=0$ has solutions $r^{n}$ and $r^{-n}$; boundedness at the origin removes $r^{-n}$ for $n\ge1$ and the logarithm for $n=0$. Summing gives the stated family.

## Worked example

Take $u=r^2\cos2\theta$.

**Step 1.** In Cartesian coordinates $u=x^2-y^2$, so $\Delta u=2-2=0$: harmonic.

**Step 2.** $R=r^2$ and $\Theta=\cos2\theta$ satisfy $r^2R''+rR'-4R=4r^2+2r^2-4r^2=2r^2\cdot$ ... evaluating, $r^2\cdot2+2r^2-4r^2=0$.

**Step 3.** On the unit circle $u=\cos2\theta$, whose mean is zero.

**Answer.** $u(r,\theta)=r^2\cos2\theta$ is harmonic with boundary values $\cos2\theta$.

**Check.** $u_{xx}+u_{yy}=2-2=0$ in Cartesian coordinates, independently of the polar computation.

### Common mistake

Allowing $n$ to be non-integer, which gives functions that are not single valued on the disc, or keeping $r^{-n}$ inside a region containing the origin.
