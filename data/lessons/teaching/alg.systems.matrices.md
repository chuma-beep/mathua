# Solving Systems with Matrices

**Augmented matrix:** a rectangular array holding the coefficients of a linear system with the constants in an extra column, reduced by row operations to solve the system.

## Building the augmented matrix

Each equation contributes a row, with the coefficient of each variable in its own column and the constant in the rightmost augmented column. Missing variables get a zero, which keeps the columns aligned, and the vertical bar separates the coefficients from the constants. Once the system is in this form the variables themselves are absent from the work, and only the numbers are manipulated.

## Row operations

Three operations preserve the solution set: swap two rows, multiply a row by a nonzero constant, and add a multiple of one row to another. These correspond to reordering equations, scaling an equation, and adding a multiple of one equation to another. Reducing to row-echelon form with these operations turns the system into one that is solved by back-substitution, and reducing further to reduced row-echelon form reads the solution directly.

## Reading the outcome

The reduced matrix states plainly whether the system has one solution, none, or infinitely many. A pivot in every variable column gives a single solution; a row of zeros in the coefficient part with a nonzero constant states an impossibility and gives none; and a missing pivot gives a free variable and hence infinitely many solutions. The matrix reports the geometry of the system in a single glance.

## Theorem (matrix form of a linear system)

The system $a_1x+b_1y=c_1$, $a_2x+b_2y=c_2$ is $A\mathbf x=\mathbf b$ with $A=\begin{pmatrix}a_1&b_1\\a_2&b_2\end{pmatrix}$ and $\mathbf b=(c_1,c_2)^{\mathsf T}$, and it has a unique solution exactly when $\det A\neq0$.

## Proof

Matrix multiplication reproduces the two equations row by row. If $\det A\neq0$ then $A$ is invertible and multiplying by $A^{-1}$ gives $\mathbf x=A^{-1}\mathbf b$, which satisfies the system. If $\det A=0$ the rows are dependent, so the equations are either inconsistent or redundant.

## Worked example

Write and solve $\begin{cases}3x+2y=7\\ x-y=1\end{cases}$ in matrix form.

**Step 1.** $A=\begin{pmatrix}3&2\\1&-1\end{pmatrix}$, $\mathbf b=(7,1)^{\mathsf T}$.

**Step 2.** $\det A=-3-2=-5$, and $A^{-1}=-\frac15\begin{pmatrix}-1&-2\\-1&3\end{pmatrix}$.

**Step 3.** $\mathbf x=A^{-1}\mathbf b=-\frac15(-9,\, -4)^{\mathsf T}=(1.8,\,0.8)$.

**Answer.** $x=1.8$, $y=0.8$.

**Check.** $3(1.8)+2(0.8)=5.4+1.6=7$ and $1.8-0.8=1$.

### Common mistake

Placing the constant column inside the coefficient matrix, which turns the system into a different one.
