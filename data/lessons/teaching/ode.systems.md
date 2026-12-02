# Systems of Differential Equations

A system of first-order linear ODEs is written

\[
\mathbf{x}' = A\mathbf{x} + \mathbf{f}(t),
\]

where \(\mathbf{x}(t) \in \mathbb{R}^n\), \(A\) is a constant \(n \times n\) matrix and \(\mathbf{f}\) is a forcing term. The homogeneous case \(\mathbf{f} = 0\) is solved by eigenvectors and eigenvalues. The inhomogeneous case adds a particular solution to the homogeneous ones. The eigenvalue structure decides which of three solution forms applies, and each form has to be derived rather than guessed.

## Homogeneous systems

For \(\mathbf{x}' = A\mathbf{x}\), substitute the ansatz \(\mathbf{x} = \mathbf{v}e^{\lambda t}\). Then \(\mathbf{x}' = \lambda \mathbf{v} e^{\lambda t}\) and \(A\mathbf{x} = A\mathbf{v}e^{\lambda t}\), so the ansatz solves the system exactly when

\[
A\mathbf{v} = \lambda \mathbf{v}.
\]

Thus \(\lambda\) is an eigenvalue of \(A\) and \(\mathbf{v}\) a corresponding eigenvector.

**Real distinct eigenvalues.** If \(\lambda_1 \ne \lambda_2\) are real with eigenvectors \(\mathbf{v}_1, \mathbf{v}_2\), the solutions \(\mathbf{v}_1 e^{\lambda_1 t}\) and \(\mathbf{v}_2 e^{\lambda_2 t}\) are independent, and the general solution is

\[
\mathbf{x}(t) = C_1 \mathbf{v}_1 e^{\lambda_1 t} + C_2 \mathbf{v}_2 e^{\lambda_2 t}.
\]

**Example.** Solve \(\mathbf{x}' = \begin{pmatrix} 3 & 1 \\ 1 & 3 \end{pmatrix}\mathbf{x}\). The characteristic polynomial is \((3-\lambda)^2 - 1 = \lambda^2 - 6\lambda + 8\), so \(\lambda_1 = 4\) and \(\lambda_2 = 2\). For \(\lambda = 4\), \((A - 4I)\mathbf{v} = 0\) gives the vector \((1,1)\); for \(\lambda = 2\), \((A - 2I)\mathbf{v} = 0\) gives \((1,-1)\). The general solution is

\[
\mathbf{x}(t) = C_1 \begin{pmatrix} 1 \\ 1 \end{pmatrix} e^{4t} + C_2 \begin{pmatrix} 1 \\ -1 \end{pmatrix} e^{2t}.
\]

## Complex and repeated eigenvalues

**Complex eigenvalues.** Suppose \(\lambda = a + bi\) with \(b \ne 0\) is an eigenvalue and \(\mathbf{v} = \mathbf{p} + i\mathbf{q}\) an eigenvector with real vectors \(\mathbf{p}, \mathbf{q}\). The complex solution is \(\mathbf{v}e^{(a+bi)t}\). Its real and imaginary parts are each real solutions, because \(A\) is real:

\[
\mathbf{x}_1(t) = e^{at}\big(\mathbf{p}\cos bt - \mathbf{q}\sin bt\big), \qquad
\mathbf{x}_2(t) = e^{at}\big(\mathbf{p}\sin bt + \mathbf{q}\cos bt\big).
\]

The real part \(a\) controls growth or decay, the imaginary part \(b\) controls oscillation, and the eigenvector supplies the directions. Writing the real solution as \(e^{at}(\cos bt + i\sin bt)\) alone is not a real solution: it drops the eigenvector and keeps the imaginary unit.

**Example.** For \(A = \begin{pmatrix} 0 & -1 \\ 1 & 0 \end{pmatrix}\) the eigenvalues are \(\pm i\), so \(a = 0\) and \(b = 1\). The eigenvector for \(i\) is \((1,-i)\), giving \(\mathbf{p} = (1,0)\) and \(\mathbf{q} = (0,-1)\). The two real solutions are

\[
\mathbf{x}_1(t) = \begin{pmatrix} \cos t \\ \sin t \end{pmatrix}, \qquad
\mathbf{x}_2(t) = \begin{pmatrix} \sin t \\ -\cos t \end{pmatrix}.
\]

The first solution moves counterclockwise around the unit circle. The second satisfies \(\mathbf{x}_2(t) = \mathbf{x}_1(t - \pi/2)\), so it is the same counterclockwise motion one quarter period later.

**Repeated eigenvalues.** If \(\lambda\) has only one independent eigenvector \(\mathbf{v}\), a second solution is found from a generalized eigenvector \(\mathbf{w}\) solving

\[
(A - \lambda I)\mathbf{w} = \mathbf{v}.
\]

Then

\[
\mathbf{x}(t) = e^{\lambda t}\big(t\mathbf{v} + \mathbf{w}\big)
\]

is a solution. Differentiating gives \(e^{\lambda t}\big(\mathbf{v} + \lambda t\mathbf{v} + \lambda\mathbf{w}\big)\), while
\[
A e^{\lambda t}\big(t\mathbf{v} + \mathbf{w}\big)
= e^{\lambda t}\big(tA\mathbf{v} + A\mathbf{w}\big)
= e^{\lambda t}\big(\lambda t\mathbf{v} + \lambda\mathbf{w} + \mathbf{v}\big),
\]
using \(A\mathbf{v} = \lambda\mathbf{v}\) and \((A - \lambda I)\mathbf{w} = \mathbf{v}\). The two expressions agree. Together with \(e^{\lambda t}\mathbf{v}\) it gives the general solution

\[
\mathbf{x}(t) = C_1 e^{\lambda t}\mathbf{v} + C_2 e^{\lambda t}\big(t\mathbf{v} + \mathbf{w}\big).
\]

**Example.** For \(A = \begin{pmatrix} 1 & 1 \\ 0 & 1 \end{pmatrix}\), \(\lambda = 1\) is repeated and \(\mathbf{v} = (1,0)\) spans the eigenspace. Solving \((A - I)\mathbf{w} = \mathbf{v}\) gives \(\mathbf{w} = (0,1)\), so the general solution is

\[
\mathbf{x}(t) = C_1 e^{t}\begin{pmatrix} 1 \\ 0 \end{pmatrix} + C_2 e^{t}\begin{pmatrix} t \\ 1 \end{pmatrix}.
\]

If the repeated eigenvalue still has two independent eigenvectors, as with a multiple of the identity, the diagonal form applies and no generalized vector is needed.

## Nonhomogeneous systems

For \(\mathbf{x}' = A\mathbf{x} + \mathbf{f}(t)\), let \(X(t)\) be a fundamental matrix whose columns are \(n\) independent solutions of the homogeneous system. Then

\[
\mathbf{x}(t) = X(t)X(0)^{-1}\mathbf{x}_0 + X(t)\int_0^t X(s)^{-1}\mathbf{f}(s)\,ds,
\]

where \(\mathbf{x}(0) = \mathbf{x}_0\) is the stated initial condition. The formula assumes that the initial time is \(0\) and that \(X(0)\) is invertible, which holds for any fundamental matrix because its columns are independent at every \(t\). For an initial time \(t_0\), replace \(X(0)^{-1}\mathbf{x}_0\) by \(X(t_0)^{-1}\mathbf{x}_0\) and start the integral at \(t_0\). The first term is the homogeneous solution matching the initial data; the second is the particular solution generated by the forcing.

**Example.** Solve \(x' = 2x + 3\) with \(x(0) = 1\). Here \(X(t) = e^{2t}\), so

\[
x(t) = e^{2t}\cdot 1 + e^{2t}\int_0^t e^{-2s}\cdot 3\,ds
= e^{2t} + \frac{3}{2}\big(e^{2t} - 1\big)
= \frac{5}{2}e^{2t} - \frac{3}{2}.
\]

The check is direct: \(x(0) = 1\), and \(x'(t) = 5e^{2t}\) while \(2x + 3 = 5e^{2t} - 3 + 3 = 5e^{2t}\).

The constant forcing also has a steady state. Solving \(2x + 3 = 0\) gives \(x = -3/2\), the value the solution approaches only if the homogeneous part decays; here it grows, so the steady state is unstable and the solution leaves it. This is the same information the sign of the real part of the eigenvalue carries in the homogeneous case.

**Choosing the form.** Three questions decide the method. Are the eigenvalues real and distinct, complex, or repeated? For complex eigenvalues, is the eigenvector available in complex form so that its real and imaginary parts can be taken? For repeated eigenvalues, is there a second independent eigenvector, or is a generalized one required? Guessing a solution form without answering these questions is the most common source of missing solutions, because the repeated case loses one dimension of eigenvectors and the complex case hides two real solutions inside one complex one.

## Theorem (the stable manifold theorem for hyperbolic equilibria)

Let $\dot X=F(X)$ be $C^1$ with $F(0)=0$ and $A=DF(0)$ hyperbolic, meaning no eigenvalue has zero real part. Then near the origin the flow is topologically conjugate to its linearisation $\dot X=AX$: there are $C^1$ invariant manifolds tangent at 0 to the stable and unstable eigenspaces, of dimensions equal to the counts of eigenvalues with negative and positive real part.

## Proof

The proof splits $X=(u,v)$ along the spectral subspaces and applies the contraction mapping theorem on a space of bounded trajectories: the stable manifold is the fixed point of a map sending a candidate graph $u=\phi(v)$ to the integral of the nonlinearity along the linear flow. Hyperbolicity gives a spectral gap, hence contraction, and the implicit function theorem produces the tangent graphs; conjugacy then follows from the same estimates.

## Worked example

For the pendulum $\theta''+\sin\theta=0$ consider the upward equilibrium $\theta=\pi$.

**Step 1.** With $\varphi=\theta-\pi$, $\varphi''-\sin\varphi=0$, so the linearisation at 0 is $\varphi''-\varphi=0$ with roots $\pm1$.

**Step 2.** The equilibrium is a saddle: one stable direction, one unstable.

**Step 3.** At $\theta=0$ instead, $\theta''+\theta=0$ has roots $\pm i$, not hyperbolic, so the theorem says nothing there — correctly, since the true motion is a centre but the linearisation cannot distinguish centre from focus.

**Answer.** Upward equilibrium: hyperbolic saddle with a 1-dimensional stable and 1-dimensional unstable manifold; downward equilibrium: non-hyperbolic centre.

**Check.** Energy $E=\tfrac12(\theta')^2-\cos\theta$ is conserved and equals 1 at both equilibria, and level sets through $E=1$ cross at the top (saddle) while near the bottom they are closed.

### Common mistake

Applying linearisation at a non-hyperbolic point. For $\theta''+\theta^3=0$ the linearisation at 0 is $\theta''=0$, whose solutions do not resemble the nonlinear centre.
