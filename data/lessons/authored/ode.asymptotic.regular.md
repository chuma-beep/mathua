# Regular perturbation

A regular perturbation expands the solution in powers of a small parameter when the parameter multiplies a term that does not vanish at leading order. Each order solves the same type of problem with a known right-hand side.

## The expansion

Write the solution as a leading term plus the parameter times a correction plus higher orders. Substituting into the equation and collecting powers of the parameter produces one problem per order.

## Order by order

The leading problem is the unperturbed equation. Each correction solves a linear problem driven by the previously computed terms, so the expansion is a sequence of linear solves.

## Validity

The expansion is regular when the corrections stay smaller than the leading term across the whole domain. Near a point where the leading term vanishes the ordering can fail, which is the first warning of a singular limit.

To check your understanding, write the series, solve the leading problem and compare correction to leading term.

Regular perturbation is ordinary Taylor expansion in a parameter, and its failure is more informative than its success.

## Theorem (regular perturbation is valid on bounded times)

If $y(t;\varepsilon)=y_0(t)+\varepsilon y_1(t)+\cdots$ solves $y'=f(t,y;\varepsilon)$ with $f$ smooth in $(y,\varepsilon)$ and $y(0)$ independent of $\varepsilon$, then on any fixed interval $[0,T]$ the expansion is uniform: $y(t;\varepsilon)=y_0(t)+\varepsilon y_1(t)+O(\varepsilon^2)$, with $y_0'=f(t,y_0;0)$ and $y_1'=f_y(t,y_0;0)y_1+f_\varepsilon(t,y_0;0)$.

## Proof

The right-hand side is Lipschitz in $y$ uniformly for small $\varepsilon$ on $[0,T]$, so Gronwall's inequality bounds the difference between the true solution and the two-term expansion by $C\varepsilon^2$: writing $r=y-y_0-\varepsilon y_1$, the residual is $O(\varepsilon^2)$ and $r(0)=0$, hence $|r|\le C\varepsilon^2(e^{LT}-1)$. The bound is uniform because $T$ is fixed; it degrades like $e^{LT}$ as $T$ grows, which is exactly where secular terms appear.

## Worked example

Solve $y'=-y+\varepsilon y^2$, $y(0)=1$, to first order.

**Step 1.** $O(1)$: $y_0'=-y_0$, $y_0(0)=1$, so $y_0=e^{-t}$.

**Step 2.** $O(\varepsilon)$: $y_1'=-y_1+y_0^2$, $y_1(0)=0$, so $y_1=e^{-t}-e^{-2t}$.

**Step 3.** At $t=1$, $\varepsilon=0.1$: $y\approx0.3679+0.1(0.3679-0.1353)=0.3912$.

**Answer.** $y=e^{-t}+\varepsilon(e^{-t}-e^{-2t})+O(\varepsilon^2)$.

**Check.** The numerical solution at $t=1$ is $0.3906$, within $6\times10^{-4}$, consistent with $O(\varepsilon^2)=0.01$.

### Common mistake

Trusting the expansion for $t\sim1/\varepsilon$, where $\varepsilon y_1$ grows to order one. The error bound contains $e^{LT}$, not $T$.
