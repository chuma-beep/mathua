# GMRES

GMRES minimises the residual over a Krylov subspace. It is the standard Krylov method for nonsymmetric systems.

## Minimisation

At step k GMRES chooses the Krylov vector whose residual has the smallest norm. The least-squares problem is solved in the Arnoldi basis.

## Residual

The residual norm is available from the least-squares problem without forming the iterate. This makes the stopping test cheap.

## Restarting

Full GMRES stores k basis vectors. A restarted version keeps only m vectors and loses the optimality of the longer recurrence.

To check your understanding, minimise the residual, read the residual norm and bound the basis size.

GMRES trades storage for optimality, and restarting trades optimality back for storage.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (GMRES minimises the residual)

At step $k$, GMRES chooses $x_k\in x_0+K_k(A,r_0)$ minimising $\|b-Ax_k\|_2$. Through the Arnoldi decomposition $AV_k=V_{k+1}\bar H_k$ the problem becomes a small least-squares problem for $y$ with $x_k=x_0+V_ky$.

## Proof

Every element of the affine space has the form $x_0+V_ky$, and $b-Ax_k=r_0-AV_ky=r_0-V_{k+1}\bar H_ky$. Since $V_{k+1}$ has orthonormal columns and $r_0=\|r_0\|V_{k+1}e_1$, minimising the norm is the same as minimising $\bigl\|\,\|r_0\|e_1-\bar H_ky\bigr\|_2$, a $(k+1)\times k$ least-squares problem solved by a QR or Givens update of the Hessenberg matrix.

## Worked example

$A=\begin{pmatrix}4&1\\1&3\end{pmatrix}$, $b=(1,2)$, $x_0=0$.

**Step 1.** $v_1=b/5^{1/2}=(0.4472,0.8944)$ and $Av_1=(2.6833,3.1305)$.

**Step 2.** Orthogonalising gives $h_{11}=4.0249$ and $h_{21}=0.4472$, so $\bar H_1=\begin{pmatrix}4.0249\\0.4472\end{pmatrix}$.

**Step 3.** Minimising gives $y_1=1.2424$ and $x_1=0.5556,1.1111$, then one more step reaches the solution because $K_2=\mathbb R^2$.

**Answer.** $x=(0.0909,0.6364)$ after two iterations.

**Check.** The residual norm decreases monotonically: $2.2361$, then $0.5547$, then $0$.

### Common mistake

Forgetting that GMRES stores the whole basis, so the cost grows with the iteration count and restarts are needed in practice.
