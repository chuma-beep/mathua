# Darboux's Theorem

**Darboux's theorem:** a derivative has the intermediate value property even though it need not be continuous, so it cannot jump from one value to another.

## Derivatives cannot jump

Darboux's theorem says that if a function is differentiable then its derivative takes every value between any two of its values. The derivative need not be continuous, but the intermediate value property survives: unlike a general function, a derivative cannot have a jump discontinuity. The property continuity implies, taking intermediate values, is therefore strictly weaker than continuity, and the derivative is the standard example that separates them. Darboux's theorem is why the derivative is never discontinuous in the stepwise sense.

## Proof idea

The proof fixes two points and a value between the two derivative values, then studies an auxiliary function that subtracts the linear function with that slope. The auxiliary function has a derivative of the required value exactly where the original derivative equals the target, so it suffices to show the auxiliary function has a critical point. Since the derivative of the auxiliary function has one sign at each end, the auxiliary function cannot be monotone across the interval, and a differentiable function that is not monotone has a critical point inside, which is the point required.

## The oscillation example

The function equal to the square of the input times the sine of one over the input, with the value zero at zero, is differentiable at zero and its derivative oscillates without a limit as the input tends to zero. The derivative is therefore discontinuous at zero, which would forbid it under continuity but is permitted under Darboux's theorem because the oscillations do not jump: between any two values the derivative assumes every intermediate value. The example is the sharp witness that the intermediate value property does not imply continuity.

## Theorem (Darboux's theorem)

If $f$ is differentiable on an interval and $f'(a) < \gamma < f'(b)$ for $a < b$, then there is $c \in (a,b)$ with $f'(c) = \gamma$.

## Proof

Consider $g(x) = f(x) - \gamma x$, which is differentiable with $g'(a) < 0 < g'(b)$. Since $g'(a) < 0$, values of $g$ just right of $a$ are below $g(a)$, and since $g'(b) > 0$, values just left of $b$ are below $g(b)$. So the minimum of $g$ on $[a,b]$ is attained at an interior point $c$: the endpoints are not minimal, and by compactness a minimum exists. Fermat's theorem gives $g'(c) = 0$, hence $f'(c) = \gamma$.

## Worked example

Verify Darboux for $f(x) = x^3$ on $[-1,1]$.

**Step 1.** $f'(x) = 3x^2$, so $f'(-1) = 3$ and $f'(1) = 3$.

**Step 2.** Take $\gamma = 0$, which lies between $f'(0) = 0$ and itself.

**Step 3.** The value $0$ is attained at $x = 0$, and every value in $[0,3]$ is attained since $3x^2$ covers it.

**Answer.** The derivative image is $[0,3]$, an interval, consistent with Darboux.

**Check.** For $\gamma = 0.75$ the equation $3x^2 = 0.75$ gives $x = \pm0.5$, both inside the interval.

### Counterexample

Having the intermediate value property does not make a function a derivative. Let $f(x) = |x|$ on $[-1,1]$; it has the intermediate value property by continuity, but it is not a derivative, because a derivative has the Darboux property and also, by a theorem of Baire, is a pointwise limit of continuous functions; more decisively, if $|x|$ were $g'$ then $g$ would be differentiable with $g'(x) = 1$ for $x > 0$ and $-1$ for $x < 0$, forcing $g$ to have a corner at $0$, contradicting differentiability. That is the correct direction: derivatives satisfy Darboux, but Darboux functions need not be derivatives.
