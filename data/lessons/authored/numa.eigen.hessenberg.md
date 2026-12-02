# Hessenberg reduction

A Hessenberg reduction clears every entry below the first subdiagonal with similarity transformations. The spectrum does not change, and the QR algorithm becomes far cheaper.

## Similarity transformations

Applying \(Q^{-1}AQ\) with an orthogonal \(Q\) preserves eigenvalues and symmetry. A single Householder reflector zeroes a whole column segment at once.

## The cost

Direct reduction costs about \(\tfrac{10}{3}n^{3}\) operations, the same order as a dense LU factorisation. That cost is paid once, before any iteration begins.

## Why Hessenberg

Each QR step on a Hessenberg matrix costs \(O(n^{2})\), because only the first subdiagonal is nonzero. An unreduced matrix would cost \(O(n^{3})\) per step.

To check your understanding, apply a similarity transform, count the reduction flops and count the QR step cost.

The reduction changes the representation and never the eigenvalues.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Householder reduction to Hessenberg form)

Every square matrix is orthogonally similar to an upper Hessenberg matrix, $Q^{\mathsf T}AQ=H$, using $n-2$ Householder reflectors at a cost of about $\frac{10}{3}n^3$ flops; the eigenvalues are unchanged and the QR algorithm then works at $O(n^2)$ per step instead of $O(n^3)$.

## Proof

At step $k$ choose a reflector $P_k$ acting on coordinates $k+1,\dots,n$ that maps the $k$-th column below the subdiagonal to a multiple of $e_{k+1}$. Applying $P_k$ on both sides preserves similarity, and it introduces zeros in the $k$-th column without disturbing the zeros already created. After $n-2$ steps only the subdiagonal remains.

## Worked example

**Step 1.** $A=\begin{pmatrix}4&1&2\\1&3&0\\2&0&1\end{pmatrix}$.
**Step 2.** The first column below the diagonal is $(1,2)$, whose reflector maps it to $(\sqrt5,0)$.
**Step 3.** The transformed matrix has zeros at positions $(3,1)$ and, by symmetry of the similarity, at $(1,3)$ as well: nine nonzero entries instead of three in the lower triangle.

**Answer.** $H$ is upper Hessenberg with zeros below the subdiagonal.

**Check.** Trace $8$ and determinant $4(3)-1(1)+2(-6)=12-1-12=-1$ are unchanged, as an orthogonal similarity requires.

### Common mistake

applying the reflector only on the left, which changes the eigenvalues instead of preserving them.
