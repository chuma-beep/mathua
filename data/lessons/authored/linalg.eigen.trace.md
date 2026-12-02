# The trace as a sum of eigenvalues

## The trace

The trace of a square matrix is the sum of its diagonal entries. For a two-by-two matrix it is the sum of the two numbers on the main diagonal, and it takes one glance to compute.

Despite being so easy to read off, it carries information about the eigenvalues that is not visible on the diagonal.

## Why it is the sum

The trace equals the sum of the eigenvalues, counting each with its algebraic multiplicity. The reason is that the characteristic polynomial's second-highest coefficient is the trace with a sign, and that coefficient is also the sum of the roots by the factor theorem.

So the two descriptions of the same coefficient give the identity, which is why knowing one eigenvalue of a two-by-two matrix determines the other from the trace alone.

## Using it

The trace and the determinant together determine the eigenvalues of a two-by-two matrix, since they give their sum and their product. That is often enough to answer a question without computing a characteristic polynomial at all.

For larger matrices the pair is no longer sufficient, and the whole polynomial is needed.

## Theorem (trace and determinant as elementary symmetric functions)

The trace equals the sum of the eigenvalues and the determinant equals their product, counted with algebraic multiplicity.

## Proof

Write the characteristic polynomial as $\det(\lambda I-A)=\lambda^n-c_1\lambda^{n-1}+\cdots+(-1)^nc_n$. Expanding along the diagonal, the coefficient of $\lambda^{n-1}$ is $-\mathrm{tr}\,A$, and the constant term is $\det(-A)=(-1)^n\det A$. On the other hand the same polynomial equals $\prod(\lambda-\lambda_i)$, whose $\lambda^{n-1}$ coefficient is $-\sum\lambda_i$ and whose constant term is $(-1)^n\prod\lambda_i$. Comparing coefficients gives both identities.

## Worked example

For $A=\begin{pmatrix}4&1\\2&3\end{pmatrix}$.

**Step 1.** $\mathrm{tr}\,A=7$ and $\det A=12-2=10$.

**Step 2.** The eigenvalues are 5 and 2.

**Step 3.** $5+2=7$ and $5\cdot2=10$.

**Answer.** Trace 7 is the eigenvalue sum; determinant 10 is the product.

**Check.** The characteristic polynomial $\lambda^2-7\lambda+10$ has the stated coefficients.

### Common mistake

Using the product of the diagonal entries as the determinant for a non-triangular matrix, or summing eigenvalues without multiplicity when there is a repeated root.
