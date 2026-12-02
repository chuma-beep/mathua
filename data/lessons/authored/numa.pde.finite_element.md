# Finite elements

The finite element method approximates the solution by piecewise polynomials on a mesh. It enforces the weak form element by element, which suits irregular geometry.

## Weak form

Multiplying by a test function and integrating by parts lowers the derivative order. Boundary conditions enter the integral rather than the approximation space.

## Basis functions

Each node carries a hat function that equals one there and zero at neighbouring nodes. In one dimension n elements give n+1 nodes.

## Assembly

Element matrices are added into the global matrix at shared nodes. The global matrix is sparse because each basis function overlaps only its neighbours.

To check your understanding, multiply by a test function, draw a hat function and assemble element matrices.

The weak form moves differentiation onto test functions and leaves a sparse system.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (linear elements give a symmetric positive definite system)

The weak form of $-u''=f$ with hat functions $\varphi_i$ gives $Ku=Mf$ with
$$K_{ij}=\int\varphi_i'\varphi_j'=\frac1h\begin{pmatrix}1&-1\\-1&1\end{pmatrix},\qquad M_{ij}=\int\varphi_i\varphi_j=\frac h6\begin{pmatrix}2&1\\1&2\end{pmatrix}$$
on one element; the assembled $K$ is tridiagonal, symmetric positive definite, and the Galerkin solution is the best approximation in the energy norm.

## Proof

Multiply the equation by a test function, integrate by parts, and substitute the expansion $u_h=\sum U_j\varphi_j$: the stiffness entries are the integrals of the derivatives and the load is against the basis. Summing element contributions assembles the global matrix, which is symmetric because the bilinear form is, and positive definite because $\int(u_h')^2$ vanishes only for constant $u_h$, which the boundary conditions exclude. Galerkin orthogonality makes the error orthogonal to the trial space in the energy inner product, hence optimal.

## Worked example

**Step 1.** One element of length $h=0.5$: $K=\begin{pmatrix}2&-2\\-2&2\end{pmatrix}$ and $M=\begin{pmatrix}0.1667&0.0833\\0.0833&0.1667\end{pmatrix}$.
**Step 2.** For $f=1$ the load is $M(1,1)^{\mathsf T}=(0.25,0.25)$.
**Step 3.** With $U_0=0$ the remaining equation is $2U_1=0.25$, so $U_1=0.125$.

**Answer.** $U_1=0.125$ at the midpoint of $[0,0.5]$.

**Check.** The exact solution of $-u''=1$ with $u(0)=0,u(0.5)=0$ is $u=x(0.5-x)/2$, giving $u(0.25)=0.03125$; the element solution is far off because the mesh has one element.

### Common mistake

lumping the mass matrix and then using the consistent one for the load; the two must match or the scheme loses its accuracy.
