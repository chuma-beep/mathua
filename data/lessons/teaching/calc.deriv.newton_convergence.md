# Convergence of Newton's Method

**Newton's method:** the iteration that steps from each guess to where its tangent line meets the axis, converging quadratically near a simple root when the function is smooth.

## The step and the plant

Newton's method replaces the function near a guess by its tangent line and jumps to the point where that line crosses the axis. The step is the value of the function divided by its derivative, subtracted from the current guess. Geometrically the guess is projected along the tangent, and near a simple root the tangent points almost directly at the root, so each step roughly squares the distance. The method is the standard fast solver for equations, and the derivative condition that the slope not vanish at the root is what keeps the step from blowing up.

## Why the error squares

The error after one step is the error before, squared, times a factor built from the second and first derivatives. When the function is twice differentiable and the slope at the root is not zero, that factor is bounded near the root, so the error is roughly squared at each step. Squaring a small number makes it drastically smaller, which is the quadratic convergence that makes Newton's method worth its cost. The factor is the curvature-to-slope ratio, so a nearly straight function converges fastest.

## When it fails

Newton's method can cycle, run away, or converge to a different root. A zero derivative near the guess makes the step enormous. A poor starting point can send the iteration far from the intended root, and a function with several roots may converge to one the solver did not want. The usual fixes are a good starting bracket obtained from the intermediate value theorem, a damped step that refuses to leave the bracket, and a check on the derivative. The convergence proof is local, so a bad start voids its guarantee.

## Theorem (Local quadratic convergence of Newton method)

Let \(f\) be twice continuously differentiable, let \(f(r)=0\) and \(f'(r)\neq 0\). If \(x_n\) is close enough to \(r\), then Newton step
\[
x_{n+1}=x_n-\frac{f(x_n)}{f'(x_n)}
\]
satisfies
\[
|x_{n+1}-r|\le C|x_n-r|^2
\]
for a constant \(C\) depending on \(f\) near \(r\).

## Proof

Taylor expansion about \(x_n\) gives
\[
0=f(r)=f(x_n)+f'(x_n)(r-x_n)+\frac{f''(c)}{2}(r-x_n)^2.
\]
Divide by \(f'(x_n)\) and rearrange:
\[
r-\left(x_n-\frac{f(x_n)}{f'(x_n)}\right)=\frac{f''(c)}{2f'(x_n)}(r-x_n)^2.
\]
The left side is \(r-x_{n+1}\). Since \(f'\) is continuous and \(f'(r)\neq 0\), \(|f'(x_n)|\ge |f'(r)|/2\) near \(r\), and \(|f''(c)|\le M\) on a bounded neighbourhood, so \(C=M/|f'(r)|\) works after shrinking the neighbourhood.

## Worked example

Apply Newton to \(f(x)=x^2-2\) from \(x_0=1\). Then
\[
x_1=1-\frac{-1}{2}=1.5,\qquad x_2=1.5-\frac{0.25}{3}=1.41667.
\]
The errors are \(0.4142\), \(0.0858\) and \(0.00245\), so each error is roughly the square of the previous one times a constant near \(0.5\).

**Answer.** \(x_2=1.41667\), with error \(0.00245\) against the root \(\sqrt2=1.41421\).

**Check.** The ratio \(e_2/e_1^2=0.00245/0.00736\approx 0.333\), a bounded constant, which is the quadratic pattern. A linear method would keep a constant error ratio instead.

### Common mistake

Newton's method does not converge from every starting point. For \(f(x)=x^2-2\) started at \(0\) the derivative vanishes and the first step is undefined. For \(f(x)=x^3-2x+2\) started at \(0\) the iterates cycle between \(0\) and \(1\). Quadratic convergence is a local statement.
