# Dantzig-Wolfe decomposition

Dantzig-Wolfe writes each block as a convex combination of its extreme points. The master then chooses the weights and the pricing problem is a block optimisation.

## Extreme points as columns

Any point of a bounded block is a convex combination of its extreme points. The master's variables are the weights of those combinations.

## The master and pricing

The master enforces the coupling through the weights. Pricing maximises the reduced profit over one block, which is a small linear program.

## Reading the bound

The restricted master bounds the full optimum from the appropriate side. The difference between that bound and the best known value is the gap.

To check your understanding, multiply the extreme points by their weights, solve the restricted master and subtract the known value from the bound.

The master sees only the weights. Block detail stays inside pricing, which is why the method handles huge block-structured models.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Two facilities each have a convex cost curve described by two operating points. Facility 1 can run at \((1, 2)\) or \((3, 1)\), facility 2 at \((0, 3)\) or \((2, 2)\), where the pair is (output, cost). Demand is \(3\) units.

**Step 1.** Write each facility's feasible set as the convex hull of its points, with weights \(\lambda_{ij} \ge 0\) summing to one. The master variable is the weight vector, and the facility's contribution is the corresponding convex combination.

**Step 2.** Enumerate the combination that meets demand \(3\) at least cost. All of facility 1 at \((3,1)\) gives output \(3\), cost \(1\). Facility 2 at \((2,2)\) plus facility 1 at \((1,2)\) gives output \(3\), cost \(4\). Facility 2 at \((0,3)\) alone gives \(0\) output.

**Step 3.** So the master selects \(\lambda_{12} = 1\) for facility 1 and nothing from facility 2, giving cost \(1\).

**Answer.** Facility 1 runs at its high-output point, cost \(1\), and facility 2 is idle.

**Check.** Demand is met exactly: \(3 \ge 3\). Any mixture using facility 2 carries cost at least \(2\), so the choice is optimal.

## Derivation

Dantzig-Wolfe applies the representation theorem: a bounded polyhedron is the convex hull of its extreme points, so any feasible \(x_i\) in block \(i\) can be written \(\sum_j \lambda_{ij} x_{ij}\) with weights on the unit simplex. Substituting into the master gives a linear program in the weights with one row per coupling constraint. The pricing subproblem for block \(i\) maximises the reduced cost \( (c_i - A_i^\top y)^\top x \) over that block's own feasible set, which is small and structured. Column generation and Dantzig-Wolfe are the same algorithm seen from two sides: one adds a variable for an extreme point, the other adds a pattern.

### Common mistake

Forgetting the convexity rows \(\sum_j \lambda_{ij} = 1\). Without them the master can pick an unbounded ray or a fractional mixture that no single facility configuration realises, producing a value the original problem cannot attain.
