# Stability regions

The stability region is the set of step parameters for which a method damps the test mode. Its shape explains why some methods suit stiff decay and others suit oscillatory problems.

## Definition

The region is the set of complex numbers where the stability function has modulus at most one. It is drawn in the complex plane and contains the origin for every consistent method.

## Explicit methods

An explicit method has a polynomial stability function, so its region is bounded. The fourth-order Runge-Kutta region reaches about minus two and eight tenths along the negative real axis and does not cover the imaginary axis beyond a small interval.

## Reading the boundary

Where the boundary crosses the imaginary axis determines the stability of an undamped oscillator. A method whose region includes a segment of that axis can integrate a conservative system without artificial damping.

To check your understanding, write the modulus condition, identify the polynomial and find the imaginary crossing.

The region is a picture of a method's competence, and the two axes answer different questions: the negative real axis for decay, the imaginary axis for oscillation.

## Theorem (stability regions as level sets)

For a one-step method with amplification $R$, the stability region is $\{z\in\mathbb{C}:|R(z)|\le1\}$. Forward Euler gives the disc $|1+z|\le1$; implicit Euler gives $\{z:|1-z|\ge1\}$, the exterior of the unit disc centred at 1; RK4's region is the set where $|1+z+z^2/2+z^3/6+z^4/24|\le1$.

## Proof

The recursion $y_{n+1}=R(z)y_n$ with constant $z=h\lambda$ is bounded exactly on that set, and unbounded outside it, because $|R(z)|>1$ grows geometrically. Each region is obtained by substituting the method's $R$, which for a Runge-Kutta method is the truncated exponential of the appropriate order.

## Worked example

Check $z=-2.5$ for three methods.

**Step 1.** Forward Euler: $|1-2.5|=1.5>1$, unstable.

**Step 2.** Implicit Euler: $|1+2.5|=3.5\ge1$, stable.

**Step 3.** RK4: $1-2.5+3.125-2.604+1.628=0.649$, stable.

**Answer.** Forward Euler is unstable at $z=-2.5$; the other two are stable.

**Check.** The Euler disc has radius 1 about $-1$, so $-2.5$ lies outside, while RK4's region extends to about $-2.78$ on the real axis.

### Common mistake

Testing stability on the real axis only. Many explicit methods have regions that pinch near the imaginary axis, so a purely imaginary eigenvalue of size just beyond the real-axis extent is enough to destabilise.
