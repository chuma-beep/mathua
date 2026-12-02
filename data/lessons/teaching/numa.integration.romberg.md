# Romberg Integration

**Romberg integration:** combine trapezoid estimates at successively halved widths by Richardson extrapolation to cancel the leading error terms and raise the order.

## Extrapolating the trapezoid ladder

The composite trapezoid error has an expansion in even powers of the width. Richardson extrapolation takes two estimates at widths in the ratio two and combines them to cancel the leading term, leaving an estimate of higher order. Applied repeatedly, this builds a triangular table whose first column is the trapezoid rule and whose later columns are increasingly accurate.

## Worked: one extrapolation step

If the trapezoid estimates at widths of one half and one quarter are combined as four times the finer minus the coarser, all over three, the leading error term cancels. The combination is exact for the next order up, which for the trapezoid rule means it behaves like Simpson's rule. One more level of extrapolation reaches the order of a higher rule again.

## When it works and when it does not

Romberg integration is most effective when the integrand is smooth, so that the error expansion is clean and the extrapolation cancels real terms. A discontinuity, a singularity or a noise floor breaks the expansion and the extrapolation can make things worse. The table is cheap once the trapezoid column is computed, because the finer widths reuse the earlier sample points.

## Theorem (Romberg builds a higher-order rule from trapezoids)

With $R_{k,0}=T_{2^k}$ and
$$R_{k,j}=R_{k,j-1}+\frac{R_{k,j-1}-R_{k-1,j-1}}{4^{j}-1},$$
the column $R_{k,j}$ has error $O(h^{2j+2})$, so a few rows give very high accuracy.

## Proof

Each step is Richardson extrapolation with $p=2j$: the trapezoid error expands in even powers $h^2,h^4,\dots$ because the rule is symmetric, so one elimination removes the leading term and raises the order by two. Inducting on the column shows the error of $R_{k,j}$ is $O(h^{2j+2})$, provided $f$ is smooth enough for the expansion to hold.

## Worked example

**Step 1.** $R_{0,0}=1.85914$ ($h=1$) and $R_{1,0}=1.75393$ ($h=1/2$).
**Step 2.** $R_{1,1}=1.75393+(1.75393-1.85914)/3=1.71886$.
**Step 3.** With $R_{2,0}=1.72722$, $R_{2,1}=1.72722-0.00890=1.71832$ and $R_{2,2}=1.71832+(1.71832-1.71886)/15=1.71828$.

**Answer.** $R_{2,2}=1.71828$, exact to six digits from five function values per row.

**Check.** The diagonal converges far faster than the trapezoid column, and $R_{1,1}$ coincides with Simpson, as the theory predicts.

### Common mistake

applying the extrapolation with $4^j-1$ replaced by $2^j-1$, which is the first-order formula and gives the wrong limit.
