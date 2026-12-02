# The rank-nullity theorem

## Rank and nullity

The rank of a matrix is the dimension of its column space, which is the number of independent columns. The nullity is the dimension of its null space, which is the set of vectors the matrix sends to zero.

A matrix that collapses a dimension has a null space of dimension at least one, so the two numbers trade against each other.

## The theorem

Rank plus nullity equals the number of columns:

\[
\operatorname{rank}(A) + \operatorname{nullity}(A) = n.
\]

The number of rows does not appear, which is the part worth noticing. A matrix with five columns and rank two has a null space of dimension three, whatever its number of rows.

## What it says about solutions

The theorem is the counting behind the shape of a solution set. A system written as \(Ax = b\) has a solution only when \(b\) lies in the column space, and when it does, the solutions form a copy of the null space shifted by one particular solution.

So the nullity is how much freedom the solutions have, and the rank is how much of the space the matrix can reach.

## Theorem (rank–nullity)

For an $m\times n$ matrix $A$, $\mathrm{rank}(A)+\mathrm{nullity}(A)=n$.

## Proof

Let $r=\mathrm{rank}(A)$ and choose a basis $u_1,\dots,u_r$ of the column space, with preimages $v_i$ mapping to $u_i$. Extend a basis $z_1,\dots,z_{n-r}$ of the null space to a basis of $\mathbb R^n$ by adjoining the $v_i$; the images of the $v_i$ span the column space, and the $z_j$ map to zero. Counting gives $r+(n-r)=n$, and the union is independent because a relation among all of them maps to a relation among the $u_i$, forcing the $v$-coefficients to vanish, then the $z$-coefficients by their independence.

## Worked example

Take $A=\begin{pmatrix}1&2&3\\2&4&6\end{pmatrix}$.

**Step 1.** The second row is twice the first, so $\mathrm{rank}(A)=1$.

**Step 2.** Null space: $x+2y+3z=0$ has two free variables, so nullity $=2$.

**Step 3.** $1+2=3=n$.

**Answer.** Rank 1, nullity 2, and a basis of the null space is $(-2,1,0)$, $(-3,0,1)$.

**Check.** $A(-2,1,0)^T=(-2+2,\,-4+4)=(0,0)$ and $A(-3,0,1)^T=(0,0)$.

### Common mistake

Computing nullity as the number of zero rows. Zero rows reduce the rank; the nullity is the count of free variables, which equals the number of non-pivot columns.
