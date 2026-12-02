# Difference in differences

Difference in differences compares the change in a treated group with the change in an untreated group. The common trend assumption supplies the counterfactual change.

## The estimator

The estimate is the treated change minus the control change. Each change is a post-period mean minus a pre-period mean.

## The table

A two-by-two table has four cells. The estimate combines them with signs plus, minus, minus, plus.

## The assumption

Without treatment the two groups would have followed parallel trends. That assumption is not testable from the post period alone.

To check your understanding, take the treated change, fill the four cells and state parallel trends.

Difference in differences removes a fixed group effect by differencing twice.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (difference in differences removes fixed group effects)

With two groups and two periods, the estimate is
$$\hat\tau=\bigl(\bar Y_{T,\text{post}}-\bar Y_{T,\text{pre}}\bigr)-\bigl(\bar Y_{C,\text{post}}-\bar Y_{C,\text{pre}}\bigr),$$
identified under parallel trends: absent treatment, the two groups would have changed by the same amount.

## Proof

The first difference removes any time-invariant group effect, since it is subtracted from itself. The second difference removes any common time effect, since it appears in both groups. What remains is the differential change, which equals the treatment effect under parallel trends because the counterfactual change of the treated group is assumed equal to the observed change of the control.

## Worked example

**Step 1.** Treated group: 10 then 15; control: 8 then 9.
**Step 2.** Changes $+5$ and $+1$.
**Step 3.** $\hat\tau=5-1=4$.

**Answer.** effect estimate $4$.

**Check.** If the control had also risen by 5 the estimate would be zero, which is the correct answer under a common trend with no treatment effect.

### Common mistake

comparing post-period means only; the groups may differ for reasons unrelated to treatment, which is exactly what the differencing removes.
