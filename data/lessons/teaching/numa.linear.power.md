# The Power Method

**Power method:** repeatedly multiply a vector by the matrix and normalise, so the vector grows toward the dominant eigenvector and the growth factor approaches the dominant eigenvalue.

## Letting the dominant direction win

Most vectors can be written as a combination of the matrix's eigenvectors. Each multiplication by the matrix stretches each component by its eigenvalue, so after many multiplications the component with the largest eigenvalue dominates the rest. Normalising after each step keeps the numbers manageable while the direction settles down.

## Worked: a symmetric matrix

For the symmetric matrix with diagonal entries two and two and off-diagonal entry one, the eigenvalues are three and one. After enough steps the iterate lines up with the eigenvector of the eigenvalue three, and the ratio of successive normalised values approaches three. The power method therefore returns the dominant eigenvalue, three.

## Rate, limits and variants

The method converges at a rate set by the ratio of the second-largest eigenvalue to the largest, so it is slow when they are close. It needs the dominant eigenvalue to be unique in absolute value, or the iteration will oscillate between competing directions. The inverse power method uses the inverse of the matrix to find the eigenvalue nearest a chosen shift instead.

## Theorem (the power method converges at the eigenvalue ratio)

If $A$ has a simple dominant eigenvalue $\lambda_1$ with $|\lambda_1|>|\lambda_2|\ge\cdots$, then the power iteration $v_{k+1}=Av_k/\|Av_k\|$ converges to the dominant eigenvector with $\|v_k-v_1\|=O(|\lambda_2/\lambda_1|^k)$, and the Rayleigh quotient converges to $\lambda_1$ twice as fast.

## Proof

Expand $v_0=\sum c_iu_i$ in the eigenbasis. Then $A^kv_0=\sum c_i\lambda_i^ku_i=\lambda_1^k\bigl(c_1u_1+\sum_{i\ge2}c_i(\lambda_i/\lambda_1)^ku_i\bigr)$; normalising removes $\lambda_1^k$, and every other term decays like $|\lambda_i/\lambda_1|^k$. The Rayleigh quotient is stationary at an eigenvector, so its error is quadratic in the eigenvector error.

## Worked example

**Step 1.** $A=\begin{pmatrix}2&1\\1&2\end{pmatrix}$, $v_0=(1,0)$, eigenvalues 3 and 1.
**Step 2.** $Av_0=(2,1)$ and the Rayleigh quotient is $\frac{(2,1)\cdot(5,4)}{5}=\frac{14}{5}=2.8$.
**Step 3.** Next $w=(5,4)$ gives quotient $\frac{122}{41}=2.9756$, then $2.9973$.

**Answer.** the quotients $2.8$, $2.9756$, $2.9973$ approach 3 with ratio about $1/9$ per step.

**Check.** The ratio $|\lambda_2/\lambda_1|=1/3$ governs the eigenvector, and the Rayleigh quotient converges with its square, $1/9$, which is what the quotients show.

### Common mistake

applying the power method when the two largest eigenvalues have equal modulus; the iterates then oscillate and do not converge.
