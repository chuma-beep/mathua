# Homogeneous Linear Systems

A homogeneous system has the form \(A\mathbf{x}=\mathbf{0}\). The zero vector always solves it, so the interesting question is whether there are other solutions.

## Trivial and Nontrivial Solutions

The solution \(\mathbf{x}=\mathbf{0}\) is called the trivial solution. A nontrivial solution exists exactly when the columns of \(A\) are linearly dependent. For a square matrix this happens precisely when \(\det A=0\).

For example, the system

\[
x+2y=0,\qquad 3x+6y=0
\]

has determinant \(1\cdot 6-2\cdot 3=0\), so it has infinitely many solutions. Setting \(y=t\) gives \(x=-2t\).

## Free Variables and the Null Space

The set of all solutions of \(A\mathbf{x}=\mathbf{0}\) is the null space of \(A\). Its dimension is the nullity,

\[
\operatorname{nullity}(A)=n-\operatorname{rank}(A),
\]

where \(n\) is the number of columns. Each free variable contributes one parameter to the solution set.

If the rank equals the number of columns, the null space contains only the zero vector. If the rank is smaller, the null space contains a line, a plane or a higher-dimensional subspace.

## Solving with Row Reduction

To solve a homogeneous system, reduce its augmented matrix to row echelon form. The right-hand column stays zero throughout, so it is enough to reduce \(A\) itself.

Pivot columns correspond to basic variables. Nonpivot columns correspond to free variables. Express each basic variable in terms of the free variables, then write the solution as a linear combination of vectors.

For the system above, the reduced matrix has one pivot and one free variable. The null space is the line spanned by \((-2,1)\).

## Theorem (homogeneous solution sets are subspaces)

The solution set of $Ax=0$ is a subspace of $\mathbb R^n$ of dimension $n-\mathrm{rank}(A)$; for $Ax=b$ with $b\ne0$ the solution set is a translate of that subspace and is not a subspace.

## Proof

If $Ax=0$ and $Ay=0$ then $A(x+y)=0$ and $A(cx)=0$, and $0$ is a solution, so the set is nonempty and closed under the operations: by the subspace test it is a subspace. Its dimension is the nullity $n-\mathrm{rank}(A)$ by rank–nullity. For $b\ne0$, if $x_p$ is one solution then every solution is $x_p+z$ with $Az=0$, and $0$ is not a solution, so the set is not a subspace.

## Worked example

Solve $x+2y+3z=0$.

**Step 1.** One pivot and two free variables, so the null space has dimension $2$.

**Step 2.** Basis: $y=1,z=0$ gives $(-2,1,0)$; $z=1,y=0$ gives $(-3,0,1)$.

**Step 3.** The general solution is $s(-2,1,0)+t(-3,0,1)$.

**Answer.** A plane through the origin with basis $(-2,1,0)$, $(-3,0,1)$.

**Check.** Both basis vectors satisfy the equation, and they are independent, so they span the two-dimensional solution set.

### Common mistake

Describing the solutions of $x+2y+3z=6$ as a subspace. That set is an affine plane not through the origin, and it fails closure since $0$ is not a solution.
