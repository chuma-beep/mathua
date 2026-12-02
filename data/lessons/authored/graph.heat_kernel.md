# The heat kernel on a graph

The heat kernel diffuses a function over the vertices, and its long-time limit is the degree distribution.

## The equation

The heat equation on a graph is \(\frac{d}{dt}f=-Lf\), with solution \(f(t)=e^{-Lt}f(0)\). The matrix exponential is defined through the Laplacian eigenvalues.

## Spectral form

Writing \(L=\sum_i \lambda_i u_i u_i^{T}\) gives \(e^{-Lt}=\sum_i e^{-\lambda_i t}u_i u_i^{T}\). The zero eigenvalue survives forever, and every other mode decays at its own rate.

## The limit

As \(t\to\infty\) the solution approaches the projection onto the constant vector, which for a connected graph is the degree distribution divided by \(2m\). The total heat is conserved throughout.

To check your understanding, write the heat equation, expand in eigenvectors and send time to infinity.

Diffusion smooths a function until only the stationary mode remains, and the spectrum sets the rate.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the heat kernel and random walks)

For the Laplacian $L$ the matrix $H_t=e^{-tL}$ is symmetric positive semidefinite with $H_t\mathbf 1=\mathbf 1$, and its entries give the transition probabilities of the continuous-time random walk: $(H_t)_{ij}=\sum_k e^{-t\lambda_k}u_{ki}u_{kj}$ in an orthonormal eigenbasis. As $t\to\infty$, $H_t\to\frac1nJ$ on each connected component.

## Proof

The spectral theorem diagonalises $L=U\Lambda U^{\mathsf T}$, so $e^{-tL}=Ue^{-t\Lambda}U^{\mathsf T}$, which is symmetric with nonnegative eigenvalues $e^{-t\lambda_k}$. The kernel of $L$ consists of constants on components, so the zero eigenspace contributes the projection onto those constants, which is $\frac1nJ$ per component and dominates as $t\to\infty$ because every other exponential decays.

## Worked example

**Step 1.** For $P_3$ the eigenvalues are $0,1,3$ with orthonormal eigenvectors.
**Step 2.** At $t=1$ the kernel behaves like $e^{-tL}$, with the mode $\lambda=3$ suppressed by $e^{-3}=0.0498$ against $e^{-1}=0.3679$.
**Step 3.** For large $t$ the distribution approaches $(1/3,1/3,1/3)$.

**Answer.** After $t=5$ the $\lambda=1$ mode is down by $e^{-5}=0.0067$ and the walk is essentially uniform.

**Check.** Row sums of $e^{-tL}$ equal 1 because $e^{-tL}\mathbf 1=\mathbf 1$, so probability is conserved at every time.

### Common mistake

using $e^{tL}$ instead of $e^{-tL}$, which amplifies the high-frequency modes instead of damping them.
