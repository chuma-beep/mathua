# Multiple Roots and Modified Newton

**Multiple root:** a root at which the function and some of its derivatives vanish, at which ordinary Newton iteration slows to linear convergence.

## Counting the multiplicity

A root has multiplicity m when the function and its first m minus one derivatives all vanish there while the m-th derivative does not. A simple root has multiplicity one, a double root two. Near a multiple root the graph is tangent to the axis, and the flatness changes how every method behaves.

## Why Newton slows down

At a simple root the derivative is nonzero and Newton converges quadratically. At a root of multiplicity m greater than one the derivative is also zero, so the quadratic term that drives the fast convergence vanishes and the method drops to linear convergence. Each step still reduces the error, but only by the fixed factor one minus one over m.

## The modified iteration

Multiplying the Newton step by the multiplicity m restores quadratic convergence when m is known. When m is unknown it can be estimated from the ratio of successive function values. The alternative is to apply Newton to the function divided by its derivative, which has a simple root wherever the original had a multiple one.

## Theorem (multiple roots slow every method)

If $x^*$ is a root of multiplicity $m>1$, then Newton's method converges only linearly with ratio $(m-1)/m$, and the achievable accuracy in $x$ is limited by $u^{1/m}$ because a perturbation of size $\delta$ in $x$ changes $f$ by only $\delta^m$.

## Proof

Near $x^*$ write $f=(x-x^*)^mg$ with $g(x^*)\neq0$; then $f/f'=(x-x^*)/(m+(x-x^*)g'/g)$, so the Newton update removes only a fraction $1/m$ of the error, leaving the factor $(m-1)/m$. For the accuracy limit, the computed value of $f$ carries absolute error $u|f|$, which corresponds to an $x$ error $\delta$ with $\delta^m$ of the size of $u$, that is $\delta\approx u^{1/m}$.

## Worked example

Solve $(x-1)^2=0$ by Newton from $x_0=2$.
**Step 1.** $f/f'=(x-1)^2/(2(x-1))=(x-1)/2$.
**Step 2.** So $x_{k+1}=x_k-(x_k-1)/2$, giving $1.5$, $1.25$, $1.125$.
**Step 3.** The error halves each step, the ratio $(m-1)/m=1/2$ for $m=2$.

**Answer.** linear convergence with ratio $1/2$, against quadratic for a simple root.

**Check.** With $m=2$ the floating-point limit is $\sqrt{u}=1.5\times10^{-8}$, which is why the iterates stop improving near $1+10^{-8}$.

### Common mistake

Expecting quadratic convergence and stopping when the step size looks small; near a multiple root the step is small while the error is still large.
