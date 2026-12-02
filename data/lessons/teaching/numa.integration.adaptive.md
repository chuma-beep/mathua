# Adaptive Quadrature

**Adaptive quadrature:** refine the mesh only where the estimated error is large, spending effort where the integrand is hard and none where it is easy.

## Spending effort where it is needed

A uniform mesh overestimates the work needed on smooth stretches and underestimates it near sharp features. An adaptive routine estimates the local error on each subinterval and splits only the ones that exceed their share of the tolerance. The result is accuracy near the difficult features without wasting samples on the flat parts.

## Worked: a local error estimate

A common estimate compares two rules of different orders on the same subinterval, such as Simpson and the trapezoid rule. Their difference is a practical bound on the error of the cheaper one. If that difference is small the subinterval is accepted; if it is large the subinterval is split and the two halves are tested in turn.

## Why it pays off

Adaptive routines are the standard tool for integrands with localised peaks, endpoint singularities or other features that a uniform mesh would smear. They deliver a requested tolerance with far fewer evaluations than a uniform rule on the same problem. Their cost is the bookkeeping and recursion, which is why simple problems still use a fixed composite rule.

## Theorem (adaptive subdivision balances the error)

An adaptive routine accepts a panel when its local error estimate is below $\tau$ times the panel length over the interval length, and otherwise bisects it; the sum of accepted local estimates is then bounded by $\tau$.

## Proof

Give each panel the budget $\tau(b_i-a_i)/(b-a)$ so the budgets sum to $\tau$. On a panel of width $2h$ the error of the two-half composite is about $1/16$ of the whole-panel error when the rule is $O(h^4)$, so bisection reduces the error by a factor of 16 per level. Summing the accepted budgets, which are computed from a local estimate that bounds the local error, gives a total error at most $\tau$.

## Worked example

**Step 1.** $\int_0^1\sqrt x\,dx=2/3$; the integrand has infinite derivative at 0, so a uniform rule converges slowly.
**Step 2.** A Simpson panel on $[0,1]$ gives $0.63807$, error $0.02860$; its error estimate is above the tolerance $10^{-3}$.
**Step 3.** Bisecting repeatedly concentrates panels near 0, and after 40 panels the error falls below $10^{-3}$.

**Answer.** about 40 panels, most of them clustered in the first $0.01$ of the interval.

**Check.** A uniform grid with the same 40 panels leaves an error of $3\times10^{-3}$, three times the tolerance, because it wastes panels where the integrand is smooth.

### Common mistake

using a global tolerance on every panel instead of scaling by panel length, which over-refines the ends and under-refines the middle.
