# Matrix powers

A matrix power multiplies a matrix by itself repeatedly. Powers reveal nilpotence, idempotence and the long-run behaviour of a linear process.

## Multiplying a matrix by itself

The square of a matrix is the product of the matrix with itself. The entry in row i and column j is the dot product of row i with column j. Matrix multiplication is not commutative, so the order of the factors matters.

## The trace of a power

The trace of a matrix is the sum of its diagonal entries. For a power, compute the power first and then add the diagonal. The trace is invariant under cyclic permutations of a product.

## Higher powers

Repeated multiplication gives A cubed, A to the fourth and so on. A pattern often appears after the second or third power. The pattern is the fastest route for a large exponent.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (powers through diagonalisation)

If $A=PDP^{-1}$ with $D$ diagonal then $A^n=PD^nP^{-1}$ for every $n\ge1$, whose entries are combinations of the eigenvalues raised to $n$. Triangular matrices can be handled directly by induction.

## Proof

The diagonal case follows by telescoping: $(PDP^{-1})(PDP^{-1})=PD(P^{-1}P)DP^{-1}=PD^2P^{-1}$, and induction gives the general $n$. For a triangular matrix the off-diagonal entries satisfy a binomial-type recursion whose solution is a polynomial in $n$ times the eigenvalue powers, so the closed form is obtained by induction on $n$ using the recurrence for the superdiagonal.

## Worked example

Find $A^n$ for $A=\begin{pmatrix}2&1\\0&3\end{pmatrix}$.

**Step 1.** Eigenvalues $2,3$; eigenvectors $(1,0)$ for $2$ and $(1,1)$ for $3$, so $P=\begin{pmatrix}1&1\\0&1\end{pmatrix}$.

**Step 2.** Then $A^n=P\begin{pmatrix}2^n&0\\0&3^n\end{pmatrix}P^{-1}$ with $P^{-1}=\begin{pmatrix}1&-1\\0&1\end{pmatrix}$.

**Step 3.** Multiplying, $A^n=\begin{pmatrix}2^n&3^n-2^n\\0&3^n\end{pmatrix}$.

**Answer.** $A^n=\begin{pmatrix}2^n&3^n-2^n\\0&3^n\end{pmatrix}$.

**Check.** At $n=2$: $\begin{pmatrix}4&5\\0&9\end{pmatrix}$, and $A^2=\begin{pmatrix}4&2+3\\0&9\end{pmatrix}$, equal.

### Common mistake

Raising entries to powers instead of the matrix: $\begin{pmatrix}2^n&1\\0&3^n\end{pmatrix}$ is wrong, because the coupling term feeds from $2$ into $3$.
