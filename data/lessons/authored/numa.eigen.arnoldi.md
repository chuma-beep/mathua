# The Arnoldi iteration

The Arnoldi iteration generalises Lanczos to nonsymmetric matrices. It builds an orthonormal basis and an upper Hessenberg matrix whose eigenvalues approximate those of the operator.

## Gram-Schmidt

Each new vector is orthogonalised against every previous basis vector, so the recurrence is long rather than three-term. Modified Gram-Schmidt is used in practice for stability.

## The Hessenberg matrix

The projected matrix is upper Hessenberg, with coefficients taken from the orthogonalisation. It is small whenever the number of steps is small.

## Cost

Step \(k\) costs one matrix-vector product and about \(2kn\) operations for orthogonalisation, so the total is \(O(k^{2}n)\).

To check your understanding, orthogonalise the new vector, read the projection and count the products.

Arnoldi projects a large nonsymmetric problem onto a small Hessenberg one.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Arnoldi builds an orthonormal Krylov basis)

Starting from $v_1=q/\|q\|$, Arnoldi computes orthonormal $v_1,\dots,v_k$ and an upper Hessenberg $\bar H_k$ with $AV_k=V_{k+1}\bar H_k$; the cost is $O(k^2n)$ and the eigenvalues of $H_k$ are Ritz values approximating those of $A$.

## Proof

At step $j$ the vector $Av_j$ is orthogonalised against $v_1,\dots,v_j$, and the remainder, if nonzero, becomes $v_{j+1}$ after normalisation. Column $j$ of the relation is therefore $Av_j=\sum_{i\le j+1}h_{ij}v_i$, which is upper Hessenberg because no $v_i$ with $i>j+1$ appears. The span of $V_k$ is the Krylov space, so the compression $V_k^{\mathsf T}AV_k=H_k$ represents $A$ on it, and its eigenvalues are the best available approximations from that subspace.

## Worked example

**Step 1.** $A=\begin{pmatrix}4&1\\1&3\end{pmatrix}$, $q=(1,0)$.
**Step 2.** $v_1=(1,0)$, $Av_1=(4,1)$, so $h_{11}=4$ and the remainder $(0,1)$ gives $v_2=(0,1)$ with $h_{21}=1$.
**Step 3.** $Av_2=(1,3)$ gives $h_{12}=1$, $h_{22}=3$, remainder zero.

**Answer.** $H_2=\begin{pmatrix}4&1\\1&3\end{pmatrix}$, the matrix itself, since $K_2=\mathbb R^2$.

**Check.** Its eigenvalues $4.618$ and $2.382$ satisfy $\lambda^2-7\lambda+11=0$, matching those of $A$.

### Common mistake

skipping reorthogonalisation in longer runs; the computed basis then loses orthogonality and the Ritz values drift away from the true spectrum.
