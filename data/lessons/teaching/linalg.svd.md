# Singular Value Decomposition

**SVD:** Any real $A = U\Sigma V^T$ with $U, V$ orthogonal and $\Sigma$ diagonal of singular values $\sigma_i \ge 0$. Rank equals the nonzero count; truncating gives the best low-rank approximation (Eckart-Young).

## Worked: rank from singular values 5, 2, 0

Count the nonzero ones:
1. $\sigma = (5, 2, 0)$: two nonzero.
2. So rank is 2: the zero singular value marks a dead direction.
3. Best rank-1 approximation keeps just $\sigma_1 = 5$.

So the singular spectrum reads off rank and compressibility at a glance.

## Worked: largest singular value from A^TA

Given $A^TA$ eigenvalues $9, 4, 0$:
1. $\sigma_i = \sqrt{\lambda_i}$: singular values are root-eigenvalues.
2. Largest: $\sqrt{9} = 3$.
3. So $\sigma_{\max} = 3$: the top stretch factor of $A$.

So $A^TA$ converts SVD questions into symmetric eigenvalue questions.

## Vectors

$U$'s columns are left singular vectors, $V$'s are right: $Av_i = \sigma_i u_i$. The decomposition aligns domain and codomain along matched orthonormal bases.

## Theorem (the singular value decomposition)

Every $m\times n$ matrix $A$ factors as $A=U\Sigma V^{\mathsf T}$ with $U,V$ orthogonal and $\Sigma$ diagonal with nonnegative entries $\sigma_1\ge\cdots\ge\sigma_r>0$; $r=\operatorname{rank}A$, and $\sigma_i^2$ are the eigenvalues of $A^{\mathsf T}A$.

## Proof

$A^{\mathsf T}A$ is symmetric positive semidefinite, so the spectral theorem gives an orthonormal eigenbasis $v_1,\dots,v_n$ with eigenvalues $\sigma_i^2\ge0$. Define $u_i=Av_i/\sigma_i$ for $\sigma_i>0$; then $u_i^{\mathsf T}u_j=v_i^{\mathsf T}A^{\mathsf T}Av_j/\sigma_i\sigma_j=\sigma_j^2\delta_{ij}/\sigma_i\sigma_j=\delta_{ij}$, so the $u_i$ are orthonormal and extend to an orthonormal basis. For each $i$ with $\sigma_i>0$, $Av_i=\sigma_iu_i$, and for $\sigma_i=0$, $Av_i=0$; hence $A=U\Sigma V^{\mathsf T}$.

## Worked example

Take $A=\begin{pmatrix}3&0\\0&2\\0&0\end{pmatrix}$.

**Step 1.** $A^{\mathsf T}A=\begin{pmatrix}9&0\\0&4\end{pmatrix}$, so $\sigma_1=3$, $\sigma_2=2$ and the rank is 2.

**Step 2.** Right singular vectors are $e_1,e_2$; left ones are $u_1=(1,0,0)$, $u_2=(0,1,0)$, completed by $u_3=(0,0,1)$.

**Step 3.** Then $A=U\Sigma V^{\mathsf T}$ with $\Sigma=\operatorname{diag}(3,2,0)$ in the $3\times2$ shape.

**Answer.** Singular values $3$ and $2$.

**Check.** $\|A\|_F^2=9+0+0+4+0+0=13$ and $\sigma_1^2+\sigma_2^2=9+4=13$.

### Common mistake

Calling the singular values eigenvalues; only for symmetric positive semidefinite matrices do the two coincide.
