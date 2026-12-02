# Matrix norms

A matrix norm measures the size of a matrix. The 1-norm and infinity norm are maximum absolute column and row sums, and the Frobenius norm is the Euclidean length of all entries.

## The 1-norm

The induced 1-norm is the largest absolute column sum. Add the absolute values down each column and take the maximum. It measures how much the matrix can stretch a vector in the 1-norm.

## The infinity norm

The induced infinity norm is the largest absolute row sum. Add the absolute values across each row and take the maximum. It is the natural norm for bounded componentwise input.

## The Frobenius norm

The Frobenius norm squares every entry, adds the squares and takes the square root. Its square is the sum of the squared entries. It is the Euclidean norm on the matrix viewed as a long vector.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (matrix norm inequalities)

For $A\in\mathbb R^{m\times n}$, the Frobenius norm satisfies $\|A\|_2\le\|A\|_F\le\sqrt{\operatorname{rank}A}\,\|A\|_2$, and $\|A\|_2\le\sqrt{\|A\|_1\|A\|_\infty}$. Also $\|AB\|\le\|A\|\|B\|$ for each of these norms.

## Proof

The spectral norm is the largest singular value $\sigma_1$ while $\|A\|_F^2=\sum\sigma_i^2$, so the first chain follows from $\sigma_1^2\le\sum\sigma_i^2\le r\sigma_1^2$. The mixed bound follows from $\|A\|_2^2=\rho(A^TA)\le\|A^TA\|_\infty\le\|A^T\|_\infty\|A\|_\infty=\|A\|_1\|A\|_\infty$. Submultiplicativity holds because both norms are induced or Frobenius norms, for which $\|ABx\|\le\|A\|\|Bx\|$ gives the spectral case and Cauchy-Schwarz the Frobenius case.

## Worked example

For $A=\begin{pmatrix}1&2\\3&4\end{pmatrix}$ compute the three norms.

**Step 1.** $\|A\|_F=\sqrt{1+4+9+16}=\sqrt{30}=5.4772$.

**Step 2.** $A^TA=\begin{pmatrix}10&14\\14&20\end{pmatrix}$ has trace 30 and determinant 4, so eigenvalues $15\pm\sqrt{221}$ and $\|A\|_2=\sqrt{26.866}=5.1833$.

**Step 3.** $\|A\|_1=6$ (largest column sum) and $\|A\|_\infty=7$ (largest row sum).

**Answer.** $5.4772$, $5.1833$, $6$, $7$.

**Check.** $5.1833\le5.4772\le\sqrt2\cdot5.1833=7.330$, and $5.1833\le\sqrt{42}=6.481$, both satisfied.

### Common mistake

Assuming all norms agree, or using the largest entry as a norm. They differ, and only induced norms are submultiplicative in the vector sense.
