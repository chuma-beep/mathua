# Muller’s method

Muller’s method fits a quadratic through three points and uses one of its roots as the next estimate. It can converge to complex roots.

## Quadratic interpolation

Three points determine a quadratic. Muller’s method writes that quadratic and solves it with the quadratic formula.

The leading coefficient is \((y_0+y_2-2y_1)/(2h^2)\) for equally spaced points. It measures the curvature of the interpolant.

The linear coefficient is \((y_2-y_0)/(2h)\). Together with the constant term it determines the quadratic completely.

## Three starting points

Muller’s method needs three initial guesses, unlike the secant method, which needs two. The three points define the quadratic.

The method chooses the root closest to the current iterate to keep the step stable. The quadratic formula supplies both roots.

A poor triangle of points can make the interpolating quadratic nearly degenerate.

## Complex roots

Because the quadratic may have complex roots, Muller’s method can find complex solutions of real equations. Newton’s method with real arithmetic cannot leave the real line.

The discriminant decides whether the roots are real or complex. A negative discriminant means a complex conjugate pair.

Complex arithmetic makes each iteration more expensive, but it widens the set of reachable roots.

## Theorem (Muller's method fits a parabola)

Muller's method interpolates $f$ at three points by a parabola and takes the root nearest the last iterate; it converges with order about 1.84 at a simple root and can find complex roots from real starting data.

## Proof

Solving the quadratic interpolant exactly gives two candidate roots; choosing the one with the smaller magnitude update keeps the iteration stable and near the current point. The order constant 1.84 is the positive root of $x^3-x^2-x-1=0$, obtained by substituting the error recursion of the interpolating polynomial.

## Worked example

Apply one step to $f(x)=x^2+1$ from $x_0=0$, $x_1=1$, $x_2=2$.
**Step 1.** Values $1,2,5$; the divided differences give the parabola $x^2+1$ itself.
**Step 2.** Its roots are $\pm i$, so the method jumps to a complex value in one step.
**Step 3.** Starting from reals, the iterates become complex and converge to $i$.

**Answer.** $x\approx i$ after a complex step, the reason the method is used for complex roots.

**Check.** $i^2+1=0$, and the second root $-i$ is reached from the other branch of the quadratic formula.

### Common mistake

Choosing the wrong quadratic root, which sends the iterate far away and can make the method diverge on well-behaved cubics.
