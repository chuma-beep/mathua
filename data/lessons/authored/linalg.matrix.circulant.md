# Circulant matrices

A circulant matrix has each row equal to a cyclic shift of the first row. Its eigenvalues are discrete Fourier coefficients.

## Circulant determinant

For a 3x3 circulant with first row a, b and c, the determinant is a cubed plus b cubed plus c cubed minus 3abc. This is the product of the three Fourier eigenvalues. The formula is a compact test of the matrix.

## Trace

Every diagonal entry of a circulant with first row a, b and c is a. The trace is therefore 3a. The other entries of the first row do not appear on the diagonal.

## Entries

The first row is a, b and c. The second row is c, a and b. The third row is b, c and a. The (1,2) entry is b by construction.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (circulants are diagonalised by the Fourier matrix)

If $C$ is the circulant with first row $(c_0,\dots,c_{n-1})$, then $C=F\Lambda F^{*}$ with $F_{jk}=\omega^{jk}/\sqrt n$, $\omega=e^{2\pi i/n}$, and $\lambda_j=\sum_kc_k\omega^{jk}$ the discrete Fourier transform of the first row.

## Proof

A circulant is diagonalised by any vector of the form $v=(1,\omega^{j},\omega^{2j},\dots)$, because shifting the entries cyclically multiplies component $m$ by $\omega^{-j}$ and the sum telescopes to $\lambda_j$ times the same vector. Since the $n$ such vectors (for $j=0,\dots,n-1$) are orthogonal — the geometric sum $\sum_m\omega^{m(j-j')}$ vanishes unless $j=j'$ — they form a basis, giving the factorisation.

## Worked example

Take $n=3$ and first row $(1,2,3)$.

**Step 1.** $\omega=e^{2\pi i/3}=-0.5+0.8660i$.

**Step 2.** $\lambda_0=1+2+3=6$.

**Step 3.** $\lambda_1=1+2\omega+3\omega^2=1+2(-0.5+0.8660i)+3(-0.5-0.8660i)=1-1+1.7320i-1.5-2.5981i=-1.5-0.8660i$.

**Answer.** Eigenvalues $6$, $-1.5-0.8660i$ and $-1.5+0.8660i$.

**Check.** The trace is the sum of the diagonal entries, each equal to $c_0=1$, so it is $3$; and $6-1.5-1.5=3$, consistent with the sum of the eigenvalues.

### Common mistake

Forgetting that circulants are normal but not symmetric, so the eigenvalues are complex in general; and expecting the first row itself to be the eigenvector.
