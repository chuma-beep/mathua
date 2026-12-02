# Basic feasible solutions

A basic solution comes from choosing a set of columns as a basis, setting the rest to zero and solving the resulting square system. It is basic feasible when the solved values are non-negative. The vertices of a linear program's feasible region are exactly its basic feasible solutions, which is why the simplex method only visits them.

## Finding a basic solution

Choose as many columns as there are rows, require them to be linearly independent and solve the square system with the other variables at zero. The solution is a point where the chosen constraints are tight. A different basis gives a different point, and enumerating bases enumerates candidates.

## Testing feasibility

Check that every solved basic variable is non-negative and that the non-basic variables are zero. A negative value means the basis is not feasible, even though it solves the equations. Feasibility is a separate check from solving, and forgetting it is the most common error in hand computation.

## Counting possible bases

The number of ways to choose as many columns as rows from the full matrix is a binomial coefficient. For a small model this count is a concrete number, and it explains why enumeration is impractical beyond a few variables. The simplex method avoids enumeration by moving between adjacent bases.

Basic feasible solutions connect linear algebra to geometry. Each one is a vertex, and the optimal vertex is among them, which is the finite search the simplex method organizes.

## Worked example

For the system \(x_1+2x_2+x_3=4\) and \(x_2+x_3=3\), find the basic solutions.

**Step 1. Choose a basis.** The matrix is \(A=\begin{pmatrix}1&2&1\\0&1&1\end{pmatrix}\), so each basis is a pair of columns.

**Step 2. Basis \(\{1,2\}\).** Set \(x_3=0\) and solve \(x_1+2x_2=4\), \(x_2=3\), giving \(x_2=3\) and \(x_1=-2\). This basic solution is infeasible.

**Step 3. Basis \(\{1,3\}\).** Set \(x_2=0\) and solve \(x_1+x_3=4\), \(x_3=3\), giving \(x_1=1\) and \(x_3=3\). This one is feasible.

**Step 4. Basis \(\{2,3\}\).** The two columns are identical, so the basis is singular and gives no basic solution.

**Answer.** The feasible basic solution is \((1,0,3)\).

**Check.** Substitute: \(1+0+3=4\) and \(0+3=3\), both satisfied.

## Theorem

If a linear program has an optimal solution, it has one at a basic feasible solution. There are at most \(\binom{n}{m}\) of them, which is why the simplex method searches vertices rather than the whole feasible set.

### Common mistake

Assuming every choice of columns gives a basic solution. A singular basis has no solution, and a nonsingular one can still produce negative entries, which is a basic solution but not a basic feasible solution.
