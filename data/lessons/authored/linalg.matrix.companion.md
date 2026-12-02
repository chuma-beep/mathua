# Companion matrices

A companion matrix turns a monic polynomial into a matrix whose characteristic polynomial is that polynomial.

## Companion matrix

For a monic quadratic with coefficients b and c, the companion matrix has first row 0 and 1 and second row minus c and minus b. Its characteristic polynomial is lambda squared plus b lambda plus c. The construction generalises to any degree.

## Trace

The trace of the 2x2 companion matrix is minus b. The sum of the eigenvalues is therefore minus b. The constant term c is the product of the eigenvalues.

## Characteristic polynomial

The characteristic polynomial is the determinant of lambda I minus C. For the 2x2 companion it is lambda squared plus b lambda plus c. The coefficients can be read directly from the matrix.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (companion matrices realise any polynomial)

For $p(t)=t^n+c_{n-1}t^{n-1}+\cdots+c_0$, the companion matrix
$$C=\begin{pmatrix}0&0&\cdots&-c_0\\1&0&\cdots&-c_1\\0&1&\cdots&-c_2\\\vdots&&\ddots&\vdots\\0&\cdots&1&-c_{n-1}\end{pmatrix}$$
has characteristic polynomial $p$ and cyclic vector $e_1$, so $e_1,Ce_1,\dots,C^{n-1}e_1$ is a basis.

## Proof

Expand $\det(tI-C)$ along the last column: the $(n,1)$ entry contributes by induction a lower companion block, and the recursion reproduces the coefficients of $p$. The orbit of $e_1$ under $C$ is the standard basis in reverse order, since $Ce_k=e_{k+1}$ for $k<n$; independence of that orbit gives the cyclic-vector statement, and every eigenvalue of $p$ appears.

## Worked example

Take $p(t)=t^3-6t^2+11t-6=(t-1)(t-2)(t-3)$.

**Step 1.** $c_0=-6$, $c_1=11$, $c_2=-6$, so $C=\begin{pmatrix}0&0&6\\1&0&-11\\0&1&6\end{pmatrix}$.

**Step 2.** Its trace is 6 and determinant $6$, consistent with the roots summing to 6 and multiplying to 6.

**Step 3.** The eigenvalues are $1,2,3$, matching the factorisation.

**Answer.** $C$ has spectrum $\{1,2,3\}$ and characteristic polynomial $p$.

**Check.** $Ce_1=e_2$, $Ce_2=e_3$, $Ce_3=6e_1-11e_2+6e_3$; substituting the eigenvector for $\lambda=1$ into $Cv=v$ reproduces $v=(1,1,1)$ up to scale.

### Common mistake

Putting the coefficients in the wrong order, or placing them in the first row instead of the last column, which produces a different polynomial.
