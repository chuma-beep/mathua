# Anderson acceleration

Anderson acceleration mixes a fixed-point iteration with a short history of earlier residuals. The mixing often turns a slowly converging iteration into a fast one without any derivative.

## The history

The method stores the last \(m\) residuals and solves a small least-squares problem for the mixing coefficients. A history of depth \(m\) costs \(O(m^{2})\) work per step.

## The mixing step

A damping factor \(\beta\) between zero and one interpolates between the plain iterate and the accelerated one. Setting \(\beta=1\) applies the full correction and \(\beta=0\) recovers the original iteration.

## The saving

On a contraction with rate \(\rho\), plain iteration needs about \(k\) steps to cut the error by a factor 10. Acceleration usually removes a fixed fraction of those steps rather than changing the rate itself.

To check your understanding, count stored residuals, weigh the correction and count the steps saved.

The method accelerates a fixed-point map and never needs the Jacobian.

## Theorem (Anderson acceleration mixes recent residuals)

Anderson acceleration replaces a fixed-point iteration $x_{k+1}=G(x_k)$ by the combination $x_{k+1}=\sum_{i=0}^{m}\alpha_iG(x_{k-m+i})$ with weights minimising $\|\sum\alpha_if(x_{k-m+i})\|$ subject to $\sum\alpha_i=1$, where $f=G(x)-x$; it typically restores the convergence rate of the underlying method and can converge where plain iteration stalls.

## Proof

Writing $g_i=G(x_i)$ and $f_i=g_i-x_i$, the constraint $\sum\alpha_i=1$ makes the combination affine in the residuals: $\sum\alpha_ig_i=\sum\alpha_ix_i+\sum\alpha_if_i$. Choosing the weights to minimise the residual norm therefore minimises the fixed-point residual over the affine span of recent iterates, which is a least-squares problem of size $m+1$. Near a fixed point with a linear map this is equivalent to a Krylov acceleration.

## Worked example

**Step 1.** Iteration $G(x)=0.5x+1$ with fixed point 2, depth $m=1$.
**Step 2.** From $x_0=0$: $G(x_0)=1$, $f_0=1$; the single weight forced to 1 gives $x_1=1$.
**Step 3.** Next $G(x_1)=1.5$, $f_1=0.5$; minimising $\|1-0.5\alpha\|$ gives $\alpha=2$.

**Answer.** $x_2=2\cdot1.5-1\cdot1=2$, the fixed point, in one accelerated step.

**Check.** Plain iteration from $0$ reaches $2$ only in the limit; the extrapolated weight $\alpha=2$ cancels the geometric tail exactly for this linear map.

### Common mistake

using too large a depth on a noisy residual; the least-squares problem becomes ill-conditioned and the weights oscillate.
