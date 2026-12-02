# The Secant Method

**Secant method:** replace the derivative in Newton's step by the slope of the secant line through the two most recent guesses, so no derivative is needed.

## A derivative-free Newton

Newton needs the derivative, which may be expensive or unavailable. The secant method estimates it by the slope of the line through the previous two points. The update is the same as Newton's with that estimated slope, so it keeps most of the speed while using only function values. It needs two starting guesses instead of one.

## Worked: one secant step

For the function whose square is c, two guesses give two function values, and the secant slope replaces the true derivative. With c equal to two and guesses of one and two, the next point is about one and one third, already much closer to the root than either guess. The method trades the exact slope for an approximation that improves as the points converge.

## Order and robustness

The secant method converges with order about one and six tenths, faster than bisection and slower than Newton, without ever needing a derivative. It does not keep a bracket, so it can stray or diverge when the guesses are poor. Once it is near a simple root it is reliable and cheap, which is why it is a common fallback.

## Theorem (the secant method and its order)

The secant method uses $x_{k+1}=x_k-f(x_k)\dfrac{x_k-x_{k-1}}{f(x_k)-f(x_{k-1})}$ and converges with order $\varphi=(1+\sqrt5)/2\approx1.618$ at a simple root, needing one evaluation per step and no derivative.

## Proof

The update is Newton with the derivative replaced by the secant slope, whose error is $O(|x_k-x_{k-1}|)$; substituting into the Newton error relation multiplies the quadratic factor by a first-order one, leaving order $\varphi$. The exponent solves $\varphi^2=\varphi+1$, because it is exactly the relation under which the error at one step is the product of the two preceding errors.

## Worked example

Find the root of $x^2-2$ from $x_0=1$, $x_1=2$.
**Step 1.** $f(1)=-1$, $f(2)=2$, so $x_2=2-2\cdot\frac{1}{3}=1.3333$.
**Step 2.** $f(1.3333)=-0.2222$, and $x_3=1.3333+0.2222\frac{0.6667}{2.2222}=1.4$.
**Step 3.** $x_4=1.41463$, $x_5=1.41421$.

**Answer.** converges to $\sqrt2$ in five steps, between bisection's linear and Newton's quadratic rate.

**Check.** Error ratios: $0.0196$ then $0.00037$ then $4.2\times10^{-6}$; each is roughly the product of the two preceding errors to the power $\varphi$.

### Common mistake

Using two nearly equal starting points, where the denominator nearly cancels and the first step is meaningless.
