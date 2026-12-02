# Outer products

An outer product multiplies a column vector by a row vector. The result is a matrix whose entries are all pairwise products.

## The outer-product formula

For vectors u and v, the outer product u v transpose has entry u sub i times v sub j at row i and column j. Every row is a multiple of v transpose. Every column is a multiple of u.

## Trace

The trace of an outer product is the dot product of u and v. Only the products u sub i v sub i lie on the diagonal. The trace can be positive, negative or zero.

## Rank

A nonzero outer product has rank 1. Its column space is the line through u and its row space is the line through v transpose. The outer product is the building block of every rank-one matrix.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (outer products are rank one)

For nonzero $u\in\mathbb F^m$, $v\in\mathbb F^n$, the matrix $uv^{T}$ has rank one, its image is $\operatorname{span}(u)$, and every rank-one matrix arises this way.

## Proof

$(uv^T)x=u(v^Tx)$, so the image lies in $\operatorname{span}(u)$ and is nonzero because $v\neq0$ gives some $x$ with $v^Tx\neq0$. Hence the rank is exactly one. Conversely a rank-one matrix has columns all multiples of a single vector $u$, with coefficients forming $v$.

## Worked example

Take $u=(1,2)^T$, $v=(3,4)^T$.

**Step 1.** $uv^T=\begin{pmatrix}3&4\\6&8\end{pmatrix}$.

**Step 2.** Row 2 is twice row 1, so the rank is one; the trace is $11$ and the determinant is $24-24=0$.

**Step 3.** The single nonzero eigenvalue is $v^Tu=11$, with eigenvector $u$.

**Answer.** Rank one, trace 11, eigenvalues $11$ and $0$.

**Check.** $uv^Tu=(1,2)^T\cdot11=11u$, so $u$ is an eigenvector with eigenvalue 11.

### Common mistake

Confusing $uv^T$ with the dot product $u^Tv$, which is a scalar; the order of the factors decides the shape.
