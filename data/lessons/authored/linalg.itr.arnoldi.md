# Arnoldi basis construction

The Arnoldi process builds an orthonormal basis of a Krylov subspace. Each new vector is orthogonalised against all previous ones.

## Step

Multiply the last basis vector by the matrix, then orthogonalise against the existing basis. The norm of the remainder gives the next basis vector.

## Hessenberg

The coefficients of the orthogonalisation form an upper Hessenberg matrix. Its eigenvalues approximate those of the original matrix, which is the basis of iterative eigensolvers.

## Cost

Step k costs k inner products and one matrix-vector product. Storage grows linearly with k unless the process is restarted.

To check your understanding, multiply by the matrix, collect the coefficients and count inner products.

Arnoldi is Gram-Schmidt applied to a Krylov sequence, and its Hessenberg matrix is the reward.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Arnoldi relation)

Starting from $v_1=q/\|q\|$, Arnoldi produces orthonormal $v_1,\dots,v_k$ and a Hessenberg matrix $\bar H_k$ with $AV_k=V_{k+1}\bar H_k$; if $h_{k+1,k}=0$ the Krylov space is invariant and the eigenvalues of $H_k$ are eigenvalues of $A$.

## Proof

At step $j$ compute $w=Av_j$, set $h_{ij}=v_i^{\mathsf T}w$ and subtract $\sum_{i\le j}h_{ij}v_i$; the remainder is orthogonal to the earlier vectors, and dividing by its norm gives $v_{j+1}$. Column $j$ of $AV_k$ is thus $\sum_{i\le j+1}h_{ij}v_i$, which is the stated relation. When the remainder vanishes the span is invariant, so $A$ maps it into itself and the compression $H_k$ carries the spectrum.

## Worked example

$A=\begin{pmatrix}4&1\\1&3\end{pmatrix}$, $q=(1,0)$.

**Step 1.** $v_1=(1,0)$ and $Av_1=(4,1)$, so $h_{11}=4$, $w=(0,1)$, $h_{21}=1$.

**Step 2.** $v_2=(0,1)$, and $Av_2=(1,3)$ gives $h_{12}=1$, $h_{22}=3$, remainder zero.

**Answer.** $H_2=\begin{pmatrix}4&1\\1&3\end{pmatrix}$, the matrix itself.

**Check.** Eigenvalues $3.6972$ and $1.3028$ come from $H_2$ and match $\lambda^2-7\lambda+11=0$.

### Common mistake

Skipping reorthogonalisation for large $k$; classical Arnoldi then loses orthogonality and the Hessenberg eigenvalues drift.
