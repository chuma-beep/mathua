# Rank of a bilinear form

A bilinear form has a rank, the rank of any matrix that represents it. The rank measures how much of the form survives after a change of basis.

## Matrix

Fixing bases turns a bilinear form into a matrix B. A change of basis sends B to P transpose times B times P, which preserves rank.

## Nullity

The rank plus the nullity equals the dimension. The nullity counts directions that pair to zero with every vector.

## Degeneracy

A form is non-degenerate exactly when its matrix is invertible. Degeneracy is a basis-independent property, not an artefact of coordinates.

To check your understanding, represent the form, apply rank-nullity and test invertibility.

Rank is the first invariant of a bilinear form, and non-degeneracy is its first qualitative distinction.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (bilinear rank is matrix rank)

A bilinear form on $V\times W$ has a matrix $M$ relative to bases, and any two such matrices are related by $M'=P^{\mathsf T}MQ$ with invertible $P,Q$. Hence the rank is basis independent and equals the rank of the associated map $W\to V^*$.

## Proof

Changing bases transforms vectors by $x\mapsto Px$ and $y\mapsto Qy$, so the value $x^{\mathsf T}My$ becomes $x'^{\mathsf T}M'y'$ with $M'=P^{\mathsf T}MQ$. Multiplying by invertible matrices on either side preserves rank, so the rank is invariant. The map $w\mapsto(y\mapsto x^{\mathsf T}My)$ has matrix $M$ in the dual pair of bases, so its rank is $\mathrm{rank}\,M$.

## Worked example

Take $B(x,y)=x_1y_1+x_1y_2+x_2y_1+x_2y_2$ on $\mathbb R^2\times\mathbb R^2$.

**Step 1.** The matrix is $\begin{pmatrix}1&1\\1&1\end{pmatrix}$.

**Step 2.** Its rank is 1, since both rows are equal and nonzero.

**Step 3.** The form degenerates along $y\propto(1,-1)$: $B(x,(1,-1))=x_1-x_1+x_2-x_2=0$.

**Answer.** Rank 1, with a one-dimensional right radical.

**Check.** The determinant is $1\cdot1-1\cdot1=0$, confirming degeneracy.

### Common mistake

Reading the rank off the number of nonzero coefficients instead of the matrix rank; coefficients depend on the basis, rank does not.
