# Bang-bang control

When the Hamiltonian is linear in the control, the pointwise minimum sits at a bound unless the coefficient vanishes. The optimal control then switches between extremes, which is bang-bang behaviour.

## The switching function

The coefficient of the control in the Hamiltonian is the switching function. Its sign selects the lower or the upper bound, and its zeros are the candidate switching times.

## Singular arcs

If the switching function vanishes over an interval, the control is not determined by the first-order condition. A singular arc requires higher derivatives of the switching function to be analysed, and it may be optimal or not.

## Why it matters

Bang-bang controls are the rule in time-optimal problems and in actuator-limited systems. They also produce chattering when implemented on a real actuator, so the theoretical solution is often smoothed before use.

To check your understanding, read the control coefficient, detect a vanishing interval and solve time-optimal problems.

Bang-bang control is what a linear Hamiltonian implies, and the singular arc is the case where the first-order condition goes silent.

## Worked example

Minimise \(\int_0^1 x\,dt\) subject to \(\dot x = u\), \(|u| \le 1\), \(x(0) = 1\), \(x(1) = 0\).

**Step 1.** The Hamiltonian is \(H = x + p u\), linear in \(u\). Minimising over \(u \in [-1,1]\) gives \(u = -\operatorname{sign}(p)\) when \(p \ne 0\).

**Step 2.** The costate satisfies \(\dot p = -\partial H/\partial x = -1\), so \(p(t) = p_1 + (1 - t)\).

**Step 3.** If \(p\) does not change sign on \([0,1]\), the control is constant at one of the bounds. With \(u = -1\), \(x(t) = 1 - t\), which meets \(x(1) = 0\).

**Step 4.** The cost is \(\int_0^1 (1-t)\,dt = 0.5\).

**Answer.** \(u \equiv -1\), \(x(t) = 1 - t\), cost \(0.5\).

**Check.** Pontryagin's minimum condition holds with \(p(t) = c + 1 - t\) for any constant \(c\) making \(p > 0\), and the boundary conditions are satisfied exactly.

## Derivation

When the Hamiltonian is affine in the control, the minimisation over a bounded control set puts the control at a bound unless the coefficient of \(u\) vanishes. The coefficient is \(H_u = p^\top B\), so the control switches only where the switching function \(\sigma(t) = p(t)^\top B\) changes sign. A bang-bang control takes only extreme values and switches at the zeros of \(\sigma\). A singular arc occurs when \(\sigma\) vanishes on an interval; there the control is determined by successive time derivatives of \(\sigma\), not by the minimum condition alone.

### Common mistake

Assuming the control must switch at least once. On this problem the switching function keeps one sign throughout, so the optimal control is at a single bound for the whole horizon.
