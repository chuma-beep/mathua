# Linear Systems and Phase Portraits

**Linear system:** $x' = Ax$ with $A$ a constant 2-by-2 matrix. The eigenvalues of $A$ classify the equilibrium at the origin, read them, and the whole portrait follows.

## Worked: a saddle from diag(2, -3)

Take $A$ with eigenvalues 2 and $-3$:
1. Opposite signs: one direction grows, one shrinks, saddle.
2. Along the $-3$ direction trajectories approach the origin; along the 2 direction they depart.
3. Off-axis starts ride hyperbolic curves that hug the shrinking axis inbound and swing out along the growing axis.

So a saddle is unstable: almost every start eventually leaves along the growing direction.

## Worked: a node and a spiral

Take eigenvalues $-1, -2$:
1. Both real and negative: every direction shrinks, a stable node, all trajectories sink to the origin.
2. Now take $0.5 \pm 2i$: the imaginary part means rotation, the positive real part 0.5 means growth.
3. So that pair is an unstable spiral, circles winding outward.

So the recipe is: real pair, check signs (node vs saddle); complex pair, check the real part (spiral in, out, or centre when it is zero).

## Eigenvalues decide the portrait

Both negative: stable node. Both positive: unstable node. Split signs: saddle. Complex $\alpha \pm i\beta$: spiral, stable exactly when $\alpha < 0$, centre when $\alpha = 0$. A zero eigenvalue gives a whole line of equilibria instead of an isolated point.

## Theorem (classification by trace and determinant)

For $X'=AX$ with $A$ real $2\times2$, let $\tau=\operatorname{tr}A$ and $\Delta=\det A$. Then the origin is a saddle when $\Delta<0$; a node when $\Delta>0$ and $\tau^2>4\Delta$ (stable if $\tau<0$); a focus when $\Delta>0$ and $\tau^2<4\Delta$ (stable if $\tau<0$); and a centre when $\tau=0$, $\Delta>0$ provided the system is not degenerate.

## Proof

The eigenvalues solve $\lambda^2-\tau\lambda+\Delta=0$, so $\lambda_\pm=\frac{\tau\pm\sqrt{\tau^2-4\Delta}}{2}$ and $\lambda_+\lambda_-=\Delta$. Opposite signs (a saddle) require $\Delta<0$; real eigenvalues of the same sign require $\Delta>0$ and $\tau^2\ge4\Delta$, with the sign of $\tau$ fixing stability; complex conjugate eigenvalues make every trajectory spiral with the real part $\tau/2$.

## Worked example

$A=\begin{pmatrix}0&1\\-2&-2\end{pmatrix}$.

**Step 1.** $\tau=-2$, $\Delta=2$, so $\tau^2-4\Delta=4-8<0$: complex pair.

**Step 2.** $\lambda=-1\pm i$.

**Answer.** A stable focus spiralling into the origin.

**Check.** The eigenvalues from the characteristic equation $\lambda^2+2\lambda+2=0$ are $-1\pm i$, matching the classification.

### Common mistake

Reading off stability from a single entry's sign. Only $\tau$ and $\Delta$ matter, and a positive diagonal entry can coexist with a stable focus.
