# Integer programming

An integer program is a linear program whose variables may only take integer values. The restriction destroys the geometry that makes linear programming easy, because the feasible set becomes a set of lattice points and the linear relaxation is no longer exact. Modelling an integer program is mostly the art of choosing variables whose integer values mean something.

## Classifying a model

A model is an integer program when at least one variable is restricted to integers. If all variables are integer it is pure, and if only some are, it is mixed. Binary variables are the special case restricted to zero and one, and they encode yes-or-no decisions. The classification tells a solver which family of methods to use.

## Testing integrality

Take a candidate solution and check each variable that should be integral for a zero fractional part. A rounding error must be distinguished from a genuine fraction, so the test uses a tolerance. A solution that is integral is feasible for the integer problem only if it also satisfies every constraint, which rounding can break.

## Writing an integer objective

Choose variables that count or select, write the objective as a linear combination of them and add constraints that express the logical conditions. A yes-or-no choice becomes a binary variable with a linking constraint. The objective must not contain products of variables, since a product would leave the linear class.

Integer programming is where linear models meet combinatorial decisions. The modelling discipline, not the solver, is usually what decides whether an instance is tractable.

## Worked example

Solve "maximise \(5x+4y\) subject to \(6x+4y\le13\), \(x,y\ge0\) integers".

**Step 1. Enumerate \(x\).** If \(x=0\), \(y\le3.25\) so \(y=3\) with value \(12\). If \(x=1\), \(y\le1.75\) so \(y=1\) with value \(9\). If \(x=2\), \(y\le0.25\) so \(y=0\) with value \(10\).

**Step 2. Stop.** \(x\ge3\) needs \(18>13\), so it is infeasible.

**Answer.** The optimum is \((x,y)=(0,3)\) with value \(12\).

**Check.** \(6\cdot0+4\cdot3=12\le13\), and every other candidate was evaluated, so no assignment does better.

## Theorem

An integer program with a bounded feasible set is solved exactly by enumeration, which is why the interesting questions are about structure: total unimodularity, branch and bound, cuts. The linear relaxation gives an upper bound, never a solution.

### Common mistake

Rounding the LP solution. Rounding \(x=2.17\) down to \(2\) is feasible here, but rounding up is not, and rounding in general can land outside the feasible set or far from the optimum.
