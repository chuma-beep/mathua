# The transportation problem

The transportation problem moves goods from sources with supplies to destinations with demands at minimum cost. Its constraint matrix has a special structure, one row per source and one column per destination, and a basic feasible solution has one fewer positive route than the number of rows plus columns.

## Balancing a table

Add the supplies and the demands. If they differ, add a dummy source or destination with the difference and zero costs. A balanced instance has equal totals and a feasible flow. Without balancing, the constraints are inconsistent or a destination is left unmet.

## Finding a basic solution

The northwest corner rule fills the table from the top left, moving right or down as a supply or demand is exhausted. It produces a basic feasible solution with the required number of positive entries. Other rules, such as minimum cost, produce a cheaper starting point but the same structure.

## Computing a cost

Multiply each shipped quantity by its unit cost and sum. The cost is what the objective measures, and a proposed improvement is accepted only when the recomputed total is lower. The arithmetic is a check on the routing, not a substitute for the optimality test.

Transportation is the canonical structured linear program. Its table is a compact model, and its basic solutions have a counting rule that makes hand computation feasible.

## Worked example

Ship supplies \(20\) and \(30\) to demands \(10\), \(25\) and \(15\), with unit costs \(\begin{pmatrix}2&3&1\\5&4&8\end{pmatrix}\).

**Step 1. Start with a cheap allocation.** Send \(15\) from source 1 to destination 3, leaving \(5\) at source 1.

**Step 2. Fill destination 1.** Send \(5\) from source 1 and \(5\) from source 2, costing \(5\cdot2+5\cdot5=35\).

**Step 3. Fill destination 2.** Source 2 has \(25\) left, so send all of it, costing \(100\).

**Step 4. Total.** \(15+35+100=150\).

**Answer.** The cost is \(150\), with flows \(x_{11}=5\), \(x_{13}=15\), \(x_{21}=5\), \(x_{22}=25\).

**Check.** Potentials \(u=(0,3)\), \(v=(2,1,1)\) give reduced costs \(3-0-1=2\ge0\) and \(8-3-1=4\ge0\), so no improving cycle exists.

## Theorem

A transportation problem is feasible when total supply equals total demand, and its optimum can be certified by potentials with \(u_i+v_j\le c_{ij}\) on every cell and equality on the used cells. The complementary slackness conditions are exactly that certificate.

### Common mistake

Optimising each row independently. The costs couple through the shared demands, and a locally cheap row can force an expensive column elsewhere.
