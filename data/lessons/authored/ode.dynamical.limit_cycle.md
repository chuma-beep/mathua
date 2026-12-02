# Limit cycles

A limit cycle is an isolated closed orbit that nearby trajectories approach or leave. It is the standard model of a self-sustained oscillation, and its amplitude is set by the system rather than by the initial data.

## An isolated closed orbit

A closed orbit is a periodic solution. It is a limit cycle when a neighbourhood contains no other closed orbit, so the period and amplitude are not shared by a continuous family.

## Stability

The Poincare map sends a point on a cross-section to its next return. The derivative of that map at the fixed point decides whether the cycle attracts, repels, or attracts from one side and repels from the other.

## Amplitude and frequency

On a linear centre the amplitude is fixed by the initial condition. On a limit cycle the amplitude is fixed by the balance of energy gain and loss, so trajectories started inside and outside settle onto the same oscillation.

To check your understanding, identify a periodic solution, define the Poincare map and compare two initial conditions.

A limit cycle is the mechanism behind a clock, a heartbeat and a predator-prey oscillation, and all three share the same isolation property.

## Theorem (existence of a limit cycle in an annulus)

If a trapping region $A$ contains no equilibrium and is positively invariant, then $A$ contains a closed orbit, and every orbit starting in $A$ has its $\omega$-limit set a closed orbit.

## Proof

Poincaré–Bendixson: a bounded orbit in the plane has compact $\omega$-limit set; if it contained no equilibrium it must be a closed orbit (or a union of orbits joining equilibria, excluded here). Positive invariance keeps the orbit in $A$ for $t\ge0$, and compactness gives the accumulation set. The absence of equilibria rules out the remaining alternatives.

## Worked example

Van der Pol $x'=y$, $y'=\mu(1-x^2)y-x$ with $\mu>0$ small.

**Step 1.** The only equilibrium is the origin, which is an unstable focus by linearisation ($A=\begin{pmatrix}0&1\\-1&\mu\end{pmatrix}$, trace $\mu>0$).

**Step 2.** The radius derivative $r\dot r=x y(1-x^2)$ averaged over a period is positive for $r<\sqrt2$ and negative for large $r$.

**Answer.** A stable limit cycle near $r=\sqrt2$, with period about $2\pi$.

**Check.** At small amplitude the averaged radial growth is $\mu r^2/2(1-r^2/4)>0$, so the origin repels and the cycle attracts.

### Common mistake

Using eigenvalues alone to conclude a cycle exists. A stable focus has no cycle; instability of an equilibrium only makes one possible.
