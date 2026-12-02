# Primal decomposition

Primal decomposition assigns each shared resource a master variable. The master allocates, and the blocks optimise given the allocation.

## Blocks and coupling

Each block has local variables and consumes a share of a shared resource. The sum of the shares is the coupling constraint.

## The master problem

The master chooses the shares, knowing each block's value as a function of its share. The block value functions are the pieces the master assembles.

## Convergence

The master is a one-dimensional problem per resource when the value functions are convex. A line search or a cutting plane then converges quickly.

To check your understanding, count the independent blocks, count the shared resources and sum the allocated shares.

Primal decomposition keeps the blocks feasible at every step. Dual decomposition may violate the coupling until the prices settle.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Two plants must together deliver \(T = 1\) unit. Plant \(i\) produces \(t_i\) at cost \(c_i(t_i) = t_i^2\). The master chooses the split and each plant chooses its own operating point.

**Step 1.** The master's problem is \(\min t_1^2 + t_2^2\) subject to \(t_1 + t_2 = 1\), \(t_i \ge 0\).

**Step 2.** By symmetry \(t_1 = t_2 = 0.5\), with total cost \(0.5\).

**Step 3.** Present it as a price mechanism: the master announces a price \(\lambda\) per unit, and plant \(i\) minimises \(c_i(t_i) - \lambda t_i\), giving \(2t_i = \lambda\), so \(t_i = \lambda/2\).

**Step 4.** The master raises \(\lambda\) while supply falls short of \(1\): total supply is \(\lambda\), so \(\lambda = 1\) clears the market, giving \(t_i = 0.5\).

**Answer.** \(t = (0.5,0.5)\), total cost \(0.5\), clearing price \(\lambda = 1\).

**Check.** Each plant's marginal cost at \(t_i = 0.5\) is \(2t_i = 1\), equal to the clearing price, which is the first-order condition for the constrained optimum.

## Derivation

Primal decomposition allocates a shared resource \(t_i\) to each block and lets the block optimise its own decision given that allocation. If block \(i\) has value function \(V_i(t_i)\), the master solves \(\min \sum_i V_i(t_i)\) subject to \(\sum_i t_i = T\). The master's marginal value \(\lambda = -V_i'(t_i)\) is the shadow price of the resource, and optimality requires the same \(\lambda\) across blocks. Because \(V_i\) may be non-smooth, the master usually uses a cutting-plane or subgradient method with \(V_i(t_i)\) and its subgradient reported by each block.

### Common mistake

Assuming the master can evaluate \(V_i\) for free at every price. Each evaluation is a full subproblem solve, so a master that queries many prices per iteration multiplies the cost; a cutting-plane master that reuses earlier evaluations is what keeps the method practical.
