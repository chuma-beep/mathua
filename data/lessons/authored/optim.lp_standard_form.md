# Linear programming standard form

Standard form writes a linear program with a minimizing objective, equality constraints and non-negative variables. Any linear program can be rewritten this way by adding slack variables, splitting free variables and flipping the sign of a maximizing objective. The rewrite is mechanical, and it is what lets one solver accept every model.

## Converting a model

Turn a maximizing objective into a minimizing one by negating its coefficients. Turn an inequality into an equality by adding a slack variable with the right sign. Replace a free variable with the difference of two non-negative variables. Each move changes the matrix and keeps the set of attainable objective values the same.

## Reading the matrix

The constraint matrix has one row per equality and one column per variable, including slacks. The right-hand side is non-negative in standard form. The objective row lists the costs of every column. Reading the matrix back into a model is a check that the conversion preserved the meaning.

## Counting basic variables

A basic solution sets enough variables to zero that the remaining square system can be solved. The number of basic variables equals the number of equality constraints, and the number of non-basic variables is the total number of columns minus that number. This count is what makes the simplex method finite: there are finitely many bases.

Standard form is the interface between a model and a solver. Converting correctly is a prerequisite for every duality and simplex statement that follows.

## Worked example

Write "maximise \(3x+2y\) subject to \(x+y\le 4\), \(x\le 3\), \(x,y\ge 0\)" in standard form.

**Step 1. Turn maximisation into minimisation.** Minimise \(-3x-2y\).

**Step 2. Add one slack per inequality.** \(x+y+s_1=4\) and \(x+s_2=3\), with \(s_1,s_2\ge 0\).

**Step 3. Read off the data.** The constraint matrix is \(\begin{pmatrix}1&1&1&0\\1&0&0&1\end{pmatrix}\), the right side is \((4,3)\), and the cost row is \((-3,-2,0,0)\).

**Answer.** Every variable is nonnegative and every constraint is an equality, so the simplex method applies directly.

**Check.** The basic solution with slacks basic is \(s=(4,3)\), \(x=y=0\), feasible and objective \(0\), which is the starting vertex.

## Theorem

Every linear program can be written with a minimisation objective, equality constraints and nonnegative variables, by adding one slack per inequality, one surplus and one artificial variable per "at least" constraint, and splitting each free variable into its positive and negative parts. The transformed problem has the same optimal value.

### Common mistake

Leaving a surplus variable with a negative coefficient and treating it as a slack. A surplus is subtracted, so it does not give a starting basis and the artificial variable is still needed.
