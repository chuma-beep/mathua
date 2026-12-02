# Brent's method

Brent's method finds a root inside a bracket by combining three ideas: bisection for safety, the secant method for speed, and inverse quadratic interpolation for a better guess. It keeps the guarantee of bisection while often converging much faster.

## A bracket is a promise

A bracket is an interval whose endpoints give function values of opposite sign. By the intermediate value theorem, a continuous function has at least one root inside. Every step of Brent's method keeps a valid bracket, so the root cannot be lost.

Bisection halves the bracket each time. After \(n\) steps the width is the original width divided by \(2^n\). That is slow but certain, and it is the fallback whenever the faster step looks unreliable.

## Interpolation when it is safe

The secant method draws a line through two points and uses its intercept as the next guess. Inverse quadratic interpolation fits a quadratic through three points and solves it for \(x\) as a function of \(y\). When the points are well placed, these steps jump close to the root.

The danger is an extrapolated point outside the bracket or too close to an endpoint. Brent's method checks the proposed point and rejects it if it would break the bracket or fail to shrink the interval enough. Safety is checked before speed is used.

## The bisection fallback

When interpolation is rejected, the method takes a bisection step. That step is slower, but it guarantees progress. The alternation between fast interpolation and safe bisection is why Brent's method is a default choice in numerical libraries.

The worst case is linear convergence, order one, because the fallback only halves the interval. The typical case is superlinear, often close to the secant method. The guarantee is what matters: the bracket shrinks every step and the root is never abandoned.

## Theorem (Brent's method combines bracketing with interpolation)

Brent's method keeps a bracket like bisection but proposes steps by inverse quadratic interpolation or the secant rule, accepting them only when they stay inside the bracket and reduce it enough; it always converges and is superlinear in practice, with worst-case behaviour no worse than bisection.

## Proof

The safety test compares the proposed step with half the previous bracket width; if the proposal is too small or outside, a bisection step is taken. Because bisection halves the bracket every step in the worst case, convergence is guaranteed, while the interpolation steps give the superlinear rate whenever the function is smooth enough for them to be accepted.

## Worked example

Run three steps on $f(x)=x^3-x-2$ with bracket $[1,2]$.
**Step 1.** Inverse quadratic interpolation is unavailable with two points, so a secant step gives $c=1.3333$ and bracket $[1.3333,2]$.
**Step 2.** With three points $2,1.3333$ and the new value, interpolation proposes $1.5442$; it lies inside and the bracket becomes $[1.3333,1.5442]$.
**Step 3.** The next proposal $1.5217$ is accepted, giving four correct digits.

**Answer.** root $1.5214$ to four digits in three accepted steps.

**Check.** The bracket shrank from $1$ to $0.21$ to $0.0003$, faster than the $2^{-n}$ of bisection.

### Common mistake

Accepting every interpolation step without the bracket test, which loses the guarantee and can diverge for functions with flat regions.
