# Runge-Kutta-Fehlberg methods

Runge-Kutta-Fehlberg methods compute two approximations of different order from the same stages. Their difference estimates the local error.

## Compute the embedded pair

The method evaluates several stages and combines them into a fourth-order and a fifth-order estimate. The two estimates share the stage values. The higher-order estimate is usually the one carried forward.

## Estimate the local error

The difference between the two estimates is the local error estimate. It is compared with the requested tolerance. A large difference calls for a smaller step.

## Choose the next step

Scale the step by the tolerance divided by the error estimate raised to one over the order difference. The usual exponent is one fifth. Clamp the factor so the step cannot jump too far in one update.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (embedded Runge-Kutta pairs estimate their own error)

A pair of Runge-Kutta methods of orders $p$ and $p+1$ sharing the same stage evaluations produces an estimate $\mathrm{err}=|y^{(p+1)}-y^{(p)}|$ of the local error of the lower-order solution, and $\mathrm{err}$ scales like $h^{p+1}$, which is what makes adaptive step control possible.

## Proof

Both formulas evaluate $f$ at the same stage points $c_i$ and combine them with different weights $b_i$ and $\hat b_i$. Subtracting, $y^{(p+1)}-y^{(p)}=h\sum_i(\hat b_i-b_i)k_i$, and since each $k_i$ agrees with the exact derivative to $O(h^2)$, the difference is a linear functional of the local truncation errors, hence itself $O(h^{p+1})$ with the leading coefficient of the higher-order method's error. So the difference is a computable proxy for the error the method cannot otherwise see.

## Worked example

The Fehlberg 4(5) pair on $y'=y$, $y(0)=1$, $h=0.1$.

**Step 1.** The shared stages are the six standard ones; the fourth-order combination gives $1.10517037$ and the fifth-order $1.10517092$.

**Step 2.** The difference is $5.5\times10^{-7}$, close to the true fourth-order error $1.5\times10^{-7}$ in magnitude.

**Step 3.** With tolerance $10^{-6}$ this step is accepted, and the size is kept.

**Answer.** $\mathrm{err}\approx5.5\times10^{-7}$ at $h=0.1$, consistent with the $h^5$ local scaling.

**Check.** Halving $h$ should divide the estimate by 32, and it does.

### Common mistake

Treating the embedded difference as the global error. It estimates one step's local error; the accumulated error is larger, and the controller must still be conservative.
