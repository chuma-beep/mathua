# Rank factorization

A rank factorization writes a rank-one matrix as an outer product of two vectors. It exposes the row space and the column space at once.

## Rank-one factorisation

A matrix of the form u times v transpose has rank 1 when both vectors are nonzero. Every entry is the product of a component of u and a component of v. The row space is spanned by v transpose and the column space by u.

## Trace

The trace of u v transpose is the dot product of u and v. Only the diagonal entries contribute. The trace is therefore a scalar summary of the two factors.

## Sum of entries

The sum of all entries of u v transpose is the product of the sum of the components of u and the sum of the components of v. This follows by expanding the outer product. It is a quick check on a factorisation.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (rank factorisation)

Every rank-$r$ matrix factors as $A=CR$ with $C\in\mathbb F^{m\times r}$ the pivot columns of $A$ and $R\in\mathbb F^{r\times n}$ the reduced rows, and this factorisation is unique up to the choice of basis of the column space.

## Proof

Let $C$ consist of $r$ independent columns of $A$ spanning its column space. Each column $a_j$ is a unique combination $Cx_j$ because the columns of $C$ are independent, and the matrix $R$ with columns $x_j$ has rank $r$ because it contains the coordinate vectors of the pivot columns, namely the standard basis vectors. Hence $A=CR$. Any other factorisation with $C'$ of full column rank has the same column space, so $C'=CT$ for an invertible $T$ and $R'=T^{-1}R$.

## Worked example

Factor $A=\begin{pmatrix}1&2&3\\2&4&6\\1&1&1\end{pmatrix}$.

**Step 1.** Pivot columns 1 and 2, so $C=\begin{pmatrix}1&2\\2&4\\1&1\end{pmatrix}$.

**Step 2.** Column 3 is $-1$(col 1)$+2$(col 2), since $(-1)+4=3$, $(-2)+8=6$, $(-1)+2=1$.

**Step 3.** $R=\begin{pmatrix}1&0&-1\\0&1&2\end{pmatrix}$.

**Answer.** $A=CR$ with those $C$ and $R$.

**Check.** $CR$ row 1: $(1,2,3)$; row 2: $(2,4,6)$; row 3: $(1,1,1)$, all correct.

### Common mistake

Choosing $C$ as the first $r$ columns rather than the pivot columns, which need not span the column space.
