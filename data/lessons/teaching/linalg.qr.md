# QR Decomposition

**QR decomposition:** $A = QR$ with $Q$ orthogonal ($Q^TQ = I$) and $R$ upper triangular. Via Gram-Schmidt or Householder reflections; $R$'s diagonal positive by convention. It solves least squares as $Rx = Q^Tb$, stabler than the normal equations.

## Worked: normalize (1,1)

First Gram-Schmidt step on $A = [[1,1],[1,0]]$:
1. Take $a_1 = (1, 1)$.
2. Norm: $\|(1,1)\| = \sqrt{2}$.
3. So $q_1 = (1,1)/\sqrt{2}$: divide by the length just computed.

So orthonormalization is normalize-as-you-go; each $q$ is a unit vector by construction.

## Worked: count R's entries

For $2 \times 2$ upper-triangular $R$:
1. Diagonal: 2 entries.
2. Above diagonal: 1 entry.
3. So 3 possibly-nonzero entries, the zeros below the diagonal are structural.

So triangularity is a sparsity promise: half the matrix is known zeros.

## Back substitution

$Rx = Q^Tb$ solves bottom-up (back substitution), since $R$ is upper triangular. Householder reflections compute the same factorization more stably than classical Gram-Schmidt.

## Theorem (QR factorisation by Gram–Schmidt)

If $A$ has linearly independent columns $a_1,\dots,a_n$, then $A=QR$ with $Q$ orthonormal columns and $R$ upper triangular, where $q_j$ is the normalised remainder of $a_j$ after removing its components along $q_1,\dots,q_{j-1}$ and $R_{ij}=q_i^{\mathsf T}a_j$.

## Proof

Gram–Schmidt produces orthonormal $q_1,\dots,q_n$ with $\operatorname{span}(q_1,\dots,q_j)=\operatorname{span}(a_1,\dots,a_j)$ for every $j$. Hence each $a_j=\sum_{i\le j}(q_i^{\mathsf T}a_j)q_i$, a combination of $q_1,\dots,q_j$ only, which is exactly column $j$ of $QR$ with $R$ upper triangular and $Q$ collecting the $q_i$.

## Worked example

Factor $A=\begin{pmatrix}1&1\\1&0\end{pmatrix}$.

**Step 1.** $q_1=(1,1)^{\mathsf T}/\sqrt2$.

**Step 2.** $a_2-(q_1^{\mathsf T}a_2)q_1=(1,0)-\tfrac{1}{\sqrt2}\cdot\tfrac{1}{\sqrt2}(1,1)=(1,0)-(\tfrac12,\tfrac12)=(\tfrac12,-\tfrac12)$.

**Step 3.** Normalising: $q_2=(1,-1)^{\mathsf T}/\sqrt2$, and $R_{11}=\sqrt2$, $R_{12}=1/\sqrt2$, $R_{22}=1/\sqrt2$.

**Answer.** $Q=\tfrac1{\sqrt2}\begin{pmatrix}1&1\\1&-1\end{pmatrix}$, $R=\begin{pmatrix}\sqrt2&1/\sqrt2\\0&1/\sqrt2\end{pmatrix}$.

**Check.** $QR$ has first column $(1,1)/\sqrt2\cdot\sqrt2=(1,1)$ and second column $\tfrac12(1,1)+\tfrac12(1,-1)=(1,0)$, recovering $A$.

### Common mistake

Using the unnormalised remainders as columns of $Q$; without normalisation $Q^{\mathsf T}Q\neq I$ and the triangle form is lost.
