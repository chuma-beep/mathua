# Hadamard products

The Hadamard product multiplies matrices entry by entry. It is not the usual matrix product and it does not mix rows and columns.

## Entrywise product

The Hadamard product of A and B has entry A sub i j times B sub i j. The matrices must have the same shape. Each output entry depends only on the two entries in the same position.

## Trace

The trace of a Hadamard product adds the products of the diagonal entries. Off-diagonal entries do not contribute. The trace is therefore a sum of pairwise products along the diagonal.

## Sum of entries

The sum of all entries of a Hadamard product is the sum of the pairwise products. It can be computed directly from the two matrices. The operation is commutative and distributive over addition.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (Hadamard's inequality)

For $A\in\mathbb C^{n\times n}$ with columns $a_1,\dots,a_n$,
$$|\det A|\le\prod_{j=1}^{n}\|a_j\|_2,$$
with equality exactly when the columns are pairwise orthogonal or some column is zero.

## Proof

Gram-Schmidt writes $A=QR$ with $Q$ having orthonormal columns and $R$ upper triangular whose diagonal entries $r_{jj}$ are the lengths of the orthogonalised columns, each at most $\|a_j\|$. Then $|\det A|=|\det Q|\prod_j|r_{jj}|=\prod_j|r_{jj}|\le\prod_j\|a_j\|$. Equality forces $|r_{jj}|=\|a_j\|$ for every $j$, meaning no component of $a_j$ lies in the span of earlier columns, which is orthogonality.

## Worked example

Compare $A=\begin{pmatrix}1&1\\1&-1\end{pmatrix}$ and $B=\begin{pmatrix}1&1\\1&1\end{pmatrix}$.

**Step 1.** For $A$ each column has norm $\sqrt2$, so the product bound is $2$; $\det A=-2$, equality.

**Step 2.** For $B$ the bound is again $2$, but $\det B=0$: strict inequality because the columns coincide.

**Step 3.** The ratio $|\det B|/\prod\|a_j\|=0$ measures the loss of volume from degeneracy.

**Answer.** Equality for the orthogonal pair, strict inequality for the dependent pair.

**Check.** $A^TA=2I$ confirms orthogonality, which is exactly the equality condition.

### Common mistake

Using row sums instead of row norms, or claiming equality for any matrix with determinant of the predicted size.
