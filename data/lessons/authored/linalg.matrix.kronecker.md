# Kronecker products

The Kronecker product builds a larger matrix from every pair of entries. It is the tensor product written in coordinates.

## Dimensions

If A is m by n and B is p by q, then A tensor B is m p by n q. A 2x2 tensor a 2x2 is therefore 4x4. The dimensions multiply independently in each direction.

## Entries

Each entry a sub i j of A is replaced by the whole block a sub i j times B. The (1,1) entry of the product is a sub 1 1 times b sub 1 1. The block structure repeats across the larger matrix.

## Trace

The trace of a Kronecker product is the product of the traces. Every diagonal block contributes the trace of B scaled by a diagonal entry of A. Summing the blocks gives trace A times trace B.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (Kronecker product algebra)

The Kronecker product satisfies $(A\otimes B)(C\otimes D)=(AC)\otimes(BD)$ whenever the shapes are conformable, and $\operatorname{spec}(A\otimes B)=\{\lambda\mu:\lambda\in\operatorname{spec}A,\ \mu\in\operatorname{spec}B\}$.

## Proof

Both sides have $(i,k)(j,l)$ entry $\sum_{p,q}A_{ip}C_{pq}B_{jl}D_{ql}$, which agrees after regrouping the sums, so the product rule holds. For the spectrum, take eigenvectors $Ax=\lambda x$ and $By=\mu y$; then $(A\otimes B)(x\otimes y)=(Ax)\otimes(By)=\lambda\mu\,(x\otimes y)$, and the $mn$ such products are independent, giving all eigenvalues.

## Worked example

Take $A=I_2$ and $B=\begin{pmatrix}1&2\\3&4\end{pmatrix}$.

**Step 1.** $A\otimes B=\operatorname{diag}(B,B)=\begin{pmatrix}1&2&0&0\\3&4&0&0\\0&0&1&2\\0&0&3&4\end{pmatrix}$.

**Step 2.** $\operatorname{spec}B=\{5.3723,-0.3723\}$ and $\operatorname{spec}A=\{1,1\}$, so the spectrum is each eigenvalue twice.

**Step 3.** $\det(A\otimes B)=(\det A)^2(\det B)^2=1\cdot(25)=25$... computed as $(\det A)^{n}(\det B)^{m}$ with $n=m=2$: $\det B=-2$, so $\det=(-2)^2=4$.

**Answer.** Block diagonal with $\operatorname{spec}=\{5.3723,5.3723,-0.3723,-0.3723\}$ and determinant 4.

**Check.** The trace is $2(1+4)=10=2\cdot5$, the sum of the four eigenvalues.

### Common mistake

Using $\det(A\otimes B)=\det A\det B$; the correct power is $(\det A)^n(\det B)^m$ for $A$ of size $m$ and $B$ of size $n$.
