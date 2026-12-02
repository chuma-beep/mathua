# Extrapolation and Its Dangers

**Extrapolation:** estimating a function outside the range of the data, where nothing constrains the fit and the error can grow quickly.

## Beyond the data

Interpolation is safe because the data surround the query point and hold the curve in place. Extrapolation has no data beyond the last node, so the interpolant is free to swing away. The error formula makes this precise: the product of the distances to the nodes grows without bound outside the interval, and the derivative term is unbounded too.

## Worked: the growing error bound

A polynomial that fits the data well inside its interval can bend sharply just beyond the last point. Predicting twice as far out can multiply the error bound many times over, because the bound is proportional to the distances to every node. A prediction one step past the data is risky; a prediction ten steps out is usually worthless.

## The careful exceptions

Richardson extrapolation is not the same thing: it extrapolates the limit of a numerical sequence using the known form of the error, not a fitted curve beyond its data. Where a physical model constrains the behaviour outside the data, a principled extrapolation can work. Absent such a model, a prediction far outside the data should be reported with a much wider uncertainty.

## Theorem (Richardson extrapolation cancels the leading error term)

If $A(h)=A+c_1h^{p}+c_2h^{p+q}+\cdots$, then
$$A\!\left(\frac{h}{2}\right)+\frac{A(h/2)-A(h)}{2^{p}-1}=A+O(h^{p+q}),$$
so two approximations combine into one of higher order.

## Proof

Write $A(h)=A+c_1h^p+O(h^{p+q})$ and $A(h/2)=A+c_1h^p2^{-p}+O(h^{p+q})$. Multiply the second by $2^p$ and subtract the first: the $c_1$ terms cancel because $2^p\cdot2^{-p}=1$, leaving $(2^p-1)A$ plus higher order, which is the displayed combination.

## Worked example

**Step 1.** Approximate $\pi$ with the trapezoid rule on $\sin$ over $[0,\pi]$, which has error $c_1h^2$: $T(h)=3.13899$ at $h=\pi/4$ and $T(h/2)=3.14145$.
**Step 2.** $p=2$, so the combination is $T(h/2)+(T(h/2)-T(h))/3=3.14145+0.00082=3.14227$.
**Step 3.** The error falls from $2.6\times10^{-3}$ to $6.8\times10^{-4}$.

**Answer.** $3.14227$, with the leading $h^2$ term removed.

**Check.** Doubling again would reduce the remaining error by the next power, here $h^4$, consistent with the observed factor of about 4 for the original rule.

### Common mistake

applying the factor $2^p-1$ with the wrong $p$; for the trapezoid rule $p=2$, not 1.
