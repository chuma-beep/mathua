# Consensus optimization

Consensus optimisation gives each agent a local copy of a shared variable and penalises disagreement.

## Local copies

Each agent holds its own copy and has its own objective. A consensus constraint forces every copy to equal a common value.

## Averaging

The shared value is the average of the local copies. Each agent then takes a step on its own objective plus a pull toward the average.

## Agreement

The disagreement is the spread of the copies. A small spread means the agents have reached consensus.

To check your understanding, write the consensus constraint, compute the average and measure the spread.

Consensus is decomposition where the coupling is an average rather than a price.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Two agents minimise \((x-1)^2\) and \((x-5)^2\) over a shared \(x\).

**Step 1. Write the consensus form.** Minimise \(f_1(x_1)+f_2(x_2)\) subject to \(x_1=x_2\).

**Step 2. Solve.** The minimiser of the sum is the average of the individual minimisers, \(x=3\).

**Step 3. Check the value.** \(f_1(3)=4\) and \(f_2(3)=4\), so the total is \(8\), against \(0\) and \(16\) at the individual optima.

**Answer.** Consensus returns the point where the summed objective is lowest, not where any single agent is happiest.

**Check.** Moving to \(x=2\) gives \(1+9=10\), higher than \(8\), so \(3\) is correct.

## Theorem

Consensus optimisation reformulates a sum of local objectives as a shared variable with copies, and ADMM then alternates local minimisation with averaging of the copies. With convex local objectives the iterates converge to a global minimiser, not merely to a point the agents accept.

### Common mistake

Reading the averaged iterate as a vote. Consensus is minimising the summed cost, and a vote would weight each agent equally regardless of how much a change costs it.
