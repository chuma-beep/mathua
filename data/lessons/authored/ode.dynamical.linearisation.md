# Linearisation at a fixed point

Near a fixed point the dynamics is approximated by the Jacobian matrix. The trace and determinant of that matrix classify the linear phase portrait without solving the system.

## The Jacobian

The Jacobian collects the first derivatives of the field at the fixed point. A small perturbation then evolves according to the linear system whose matrix is that Jacobian, to first order in the perturbation.

## Trace and determinant

The eigenvalues solve a quadratic whose coefficients are the trace and the determinant. A negative determinant gives a saddle, and a positive determinant splits into nodes and spirals according to the discriminant.

## When the approximation is valid

The linear picture is faithful when no eigenvalue has zero real part. Such a fixed point is called hyperbolic, and the next concept records the theorem that justifies the approximation.

To check your understanding, differentiate both components, compute the trace and compute the eigenvalues.

The trace and determinant are usually easier to compute than the eigenvalues, and they already give the qualitative portrait.

## Theorem (the linearisation determines the local picture at a hyperbolic point)

Let $x'=F(x)$ with $F(0)=0$ and $F\in C^1$. Then $F(x)=Ax+o(|x|)$ with $A=DF(0)$, and if no eigenvalue of $A$ has zero real part the stability of the origin is that of $x'=Ax$.

## Proof

Taylor's theorem gives the expansion with the remainder. Solutions of the nonlinear equation and of $A x$ are compared through the variation of constants formula; the $o(|x|)$ term is integrable on a small enough ball, so the exponential contraction or expansion of $e^{At}$ dominates. Eigenvalues with negative real parts produce contraction, positive parts expansion.

## Worked example

Linearise $x'=x-y-x^3$, $y'=x+y-y^3$ at the origin.

**Step 1.** $A=\begin{pmatrix}1&-1\\1&1\end{pmatrix}$.

**Step 2.** Eigenvalues $1\pm i$, both with real part 1, so the origin is an unstable focus.

**Step 3.** The cubic terms are $o(|x|)$, so the conclusion holds near 0.

**Answer.** Unstable focus, spiralling out.

**Check.** Along $r^2=x^2+y^2$, $r\dot r=x\dot x+y\dot y=r^2-r^4+O(r^6)>0$ for small $r>0$.

### Common mistake

Concluding from the linearisation when eigenvalues are purely imaginary. For $x'=-y+x(x^2+y^2)$, $y'=x+y(x^2+y^2)$ the linearisation is a centre but the true orbits spiral outward.
