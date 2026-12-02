# The stiffness matrix

The stiffness matrix holds the integrals of derivatives of the basis functions. It is symmetric positive semidefinite, and with a mass matrix it forms the discrete operator.

## Entries

Entry \((i,j)\) is \(\int\nabla\phi_i\cdot\nabla\phi_j\). Neighbouring basis functions overlap, so the entry is nonzero only for adjacent nodes.

## Assembly cost

Each element contributes a small dense block. The total assembly cost is proportional to the number of elements times the square of the local basis size.

## Conditioning

The condition number grows like \(h^{-2}\) as the mesh is refined. Preconditioning or a multilevel solver is needed for large meshes.

To check your understanding, integrate the gradients, count element blocks and refine the mesh.

The stiffness matrix is the derivative form of the same mesh that carries the mass.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the discrete Laplacian condition number grows like h^-2)

For the $n\times n$ discrete Laplacian $K=\frac1{h^2}\mathrm{tridiag}(-1,2,-1)$ the eigenvalues are $\frac{4}{h^2}\sin^2\frac{j\pi h}{2}$, so $\kappa_2(K)=\frac{\max\sin^2}{\min\sin^2}\approx\frac{4}{\pi^2h^2}$; iterative solvers therefore need $O(h^{-1})$ iterations without preconditioning.

## Proof

The eigenvectors are the sine modes, and applying the second difference to $\sin(j\pi x)$ gives the stated eigenvalue. The maximum is at $j=n$, where the sine is 1, and the minimum at $j=1$, where the sine is about $\pi h/2$; the ratio is therefore about $4/(\pi^2h^2)$. Conjugate gradients converge in $O(\sqrt\kappa)=O(h^{-1})$ iterations, which is the motivation for multigrid and preconditioning.

## Worked example

**Step 1.** $n=10$ interior points, $h=0.1$.
**Step 2.** $\lambda_{\max}=400\sin^2(1.5708)=400$ and $\lambda_{\min}=400\sin^2(0.15708)=9.789$.
**Step 3.** $\kappa=40.86$, against the asymptotic $4/(\pi^2\cdot0.01)=40.53$.

**Answer.** $\kappa_2=40.86$ for $n=10$.

**Check.** Halving $h$ to $0.05$ gives $\lambda_{\max}=1600$ and $\lambda_{\min}=9.849$, so $\kappa=162.4$, four times larger.

### Common mistake

using the condition number of the mass matrix, which stays bounded, to argue the problem is well conditioned; it is the stiffness matrix that governs the linear algebra.
