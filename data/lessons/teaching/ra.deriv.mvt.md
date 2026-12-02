# The Mean Value Theorem

**Mean value theorem:** a differentiable function on a closed interval has a point where the instantaneous rate equals the average rate over the interval, so the tangent is parallel to the secant.

## The statement

If a function is continuous on a closed interval and differentiable on its interior, then there is at least one interior point where the derivative equals the average slope over the interval: the change in the values divided by the length of the interval. Rolle's theorem is the special case where the endpoint values are equal, so the average slope is zero and the derivative vanishes somewhere inside. The theorem is the bridge between local information, the derivative at a point, and global information, the change over an interval.

## Proof from Rolle's theorem

The mean value theorem follows from Rolle's theorem by tilting. Subtract the linear function whose graph is the secant line from the original function; the difference vanishes at both endpoints, so Rolle's theorem gives an interior point where its derivative is zero. That derivative is the original derivative minus the constant slope of the secant, so the original derivative equals the average slope at that point. This is why the mean value theorem is never proved from first principles in practice: it is Rolle's theorem with the secant removed.

## Consequences

The mean value theorem is the source of most inequalities between function values and derivatives. It shows that a function with zero derivative on an interval is constant there, that a positive derivative makes a function increasing, and that the difference between two values is bounded by the largest derivative times the distance. It also underlies the error term of the linear approximation and the convergence proofs for Newton's method, because both compare the actual change with the derivative times the step.

## Theorem (Mean value theorem)

Let $f$ be continuous on $[a,b]$ and differentiable on $(a,b)$. Then there is $c \in (a,b)$ with $f'(c) = \frac{f(b) - f(a)}{b - a}$.

## Proof

Let $m = \frac{f(b)-f(a)}{b-a}$ and $h(x) = f(x) - m(x - a)$. Then $h$ is continuous on $[a,b]$, differentiable on $(a,b)$, and $h(a) = f(a) = h(b)$. Rolle's theorem gives $c$ with $h'(c) = 0$, that is $f'(c) = m$.

## Worked example

Find the point guaranteed by the theorem for $f(x) = x^3$ on $[0,2]$.

**Step 1.** The secant slope is $\frac{8 - 0}{2 - 0} = 4$.

**Step 2.** Solve $3c^2 = 4$, giving $c = 2/\sqrt3 \approx 1.1547$.

**Step 3.** This lies in $(0,2)$.

**Answer.** $c = 2/\sqrt3$, and $f'(c) = 4$.

**Check.** $3\cdot(4/3) = 4$, so the derivative equals the secant slope, and the tangent line at $c$ is parallel to the secant.

### Counterexample

Continuity at the endpoints is required, not just differentiability inside. Let $f(x) = x$ on $[0,1)$ and $f(1) = 0$. Then $f$ is differentiable on $(0,1)$ with $f' = 1$, while the secant slope is $-1$, so no interior point satisfies the conclusion. The function jumps at the endpoint, and the mean value theorem needs the closed-interval continuity to pin the values.
