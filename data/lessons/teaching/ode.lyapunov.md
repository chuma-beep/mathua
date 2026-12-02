# Lyapunov Functions

**Lyapunov function:** $V$ with $V(x) > 0$ for $x \neq 0$ and $V(0) = 0$, whose derivative along trajectories satisfies $dV/dt < 0$. Then the equilibrium is asymptotically stable, proved without solving the ODE (the direct method).

## Worked: V = x^2 for x' = -3x

Take $V(x) = x^2$:
1. $V > 0$ away from zero and $V(0) = 0$: valid candidate.
2. Chain rule: $dV/dt = 2x \cdot (-3x) = -6x^2$.
3. At $x = 2$ this is $-24 < 0$; in fact $dV/dt < 0$ for every nonzero $x$.

So $V$ drains along every trajectory and 0 is asymptotically stable, no formula for $x(t)$ needed.

## Worked: stable but not asymptotic

Take $x' = 0$ with the same $V(x) = x^2$:
1. $V > 0$ away from zero, $V(0) = 0$: still a valid candidate.
2. But $dV/dt = 2x \cdot 0 = 0$ everywhere, never strictly negative.
3. Trajectories freeze where they start: nearby stays nearby (stable), nothing converges (not asymptotically stable).

So non-strict $dV/dt \le 0$ buys stability only; strict negativity buys convergence.

## Stability without solving

LaSalle extends the method to $dV/dt \le 0$ via invariant sets, and the converse holds too: every asymptotically stable equilibrium owns some Lyapunov function. Energy-like decay certifies stability.

## Theorem (Lyapunov's direct method)

Let $0$ be an equilibrium and $V$ a $C^1$ function with $V(0)=0$, $V>0$ nearby. If $\dot V\le0$ then $0$ is stable; if $\dot V<0$ off the equilibrium then $0$ is asymptotically stable; if $\dot V>0$ somewhere arbitrarily near $0$ then $0$ is unstable.

## Proof

For $\varepsilon>0$ choose $c>0$ with $\{V\le c\}\subset B_\varepsilon$; this is possible because $V$ is continuous with an isolated zero. Trajectories starting in that sublevel set never leave it since $\dot V\le0$, giving stability. Strict decrease plus compactness of the sublevel set forces $\omega$-limits into $\{V=0\}$... more precisely into the largest invariant subset of $\{\dot V=0\}$, which is the origin under the strict condition.

## Worked example

$x'=-x^3$, $V=x^2/2$.

**Step 1.** $\dot V=x(-x^3)=-x^4\le0$, with equality only at $x=0$.

**Step 2.** The set $\{V\le c\}$ is an interval that solutions cannot leave.

**Answer.** The origin is globally asymptotically stable, and the decay is algebraic, like $t^{-1/2}$.

**Check.** Solving, $x^{-2}=x_0^{-2}+2t$, so $x\to0$ but no exponential rate.

### Common mistake

Concluding asymptotic stability from $\dot V\le0$ alone. For $x'=0$, $y'=0$ with $V=x^2$, $\dot V=0$ everywhere and the origin is merely stable, not attracting.
