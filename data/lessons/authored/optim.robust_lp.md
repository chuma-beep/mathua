# Robust linear programs

A robust linear program protects a constraint against every coefficient inside an uncertainty set. A norm ball turns that infinite family into one cone constraint.

## Uncertainty as a norm ball

The coefficient vector is allowed to move by at most a radius in some norm. The constraint must hold at the worst point of that ball, not at its centre.

## The worst case

For a ball in the dual norm the worst shift of the left side is the radius times the norm of the variable. The worst case therefore depends on the variable only through its norm.

## The robust counterpart

Moving the worst case to the left of the bound gives one second-order cone constraint. The radius sets its right-hand side and the norm sets its tail.

To check your understanding, compute the norm of the variable, subtract the nominal value from the bound and evaluate the worst case.

The robust counterpart is conservative on purpose. It holds for every coefficient in the ball, so it can be tighter than the nominal model at the centre.

## Worked example

Minimise \(x_1 + x_2\) subject to \((2 \pm 0.2)x_1 + (3 \pm 0.2)x_2 \le 10\) and \(x \ge 0\).

**Step 1.** The worst case of the left side over the box is \(2.2x_1 + 3.2x_2\), because both coefficients are positive and \(x \ge 0\) picks the upper endpoint of each interval.

**Step 2.** The robust problem is the nominal LP \(\min x_1 + x_2\) subject to \(2.2x_1 + 3.2x_2 \le 10\).

**Step 3.** Per unit of objective, the cheaper resource is \(x_1\): \(2.2 < 3.2\). So set \(x_2 = 0\) and \(x_1 = 10/2.2\).

**Answer.** \(x_1 \approx 4.545\), \(x_2 = 0\), value \(\approx 4.545\).

**Check.** The nominal instance would have allowed \(x_1 = 5\). The uncertainty costs \(0.455\) of objective, and the robust solution stays feasible at the worst coefficient pair \((2.2, 3.2)\).

## Derivation

Let the \(i\)-th row be \(a_i^\top x \le b_i\) with \(a_i \in [\bar a_i - \delta_i \mathbf{1}, \bar a_i + \delta_i \mathbf{1}]\). Then
\[
\max_{a_i} a_i^\top x = \bar a_i^\top x + \delta_i \|x\|_1 ,
\]
which for \(x \ge 0\) is \(\bar a_i^\top x + \delta_i \mathbf{1}^\top x\), a linear constraint. For ellipsoidal uncertainty \(a_i = \bar a_i + \delta_i E u\) with \(\|u\|_2 \le 1\) the same maximum is \(\bar a_i^\top x + \delta_i \|E^\top x\|_2\), a second-order cone constraint. The worst case is attained at an extreme point of the uncertainty set, so imposing it is necessary and sufficient for every realisation.

### Common mistake

Tightening each coefficient but ignoring the signs of \(x\). With a negative \(x_j\) the worst case uses the lower endpoint, and adding \(\delta |x_j|\) with the wrong sign understates the true worst case, producing a solution that fails for an allowed coefficient vector.
