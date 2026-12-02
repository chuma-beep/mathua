# Sturm-Liouville problems

A Sturm-Liouville problem is an eigenvalue problem for a second-order equation in self-adjoint form.

## The Sturm-Liouville form

The equation is \(-(py')'+qy=\lambda wy\), with \(p\) and the weight \(w\) positive on the interval.

Writing it this way makes the self-adjointness visible, so integration by parts moves derivatives from one eigenfunction to the other without a boundary term.

With \(p=1\), \(q=0\) and \(w=1\) the equation is \(-y''=\lambda y\). Then \(\lambda=4\) has the solution \(\sin 2x\).

## Eigenvalues and eigenfunctions

The eigenvalues are real, increasing and tending to infinity. Eigenfunctions for different eigenvalues are orthogonal under the weighted integral.

Each eigenvalue has a one-dimensional space of eigenfunctions. On an interval of length \(\pi\) the eigenvalues are \(n^{2}\), so the first three are 1, 4 and 9.

## An example on an interval

Take \(p=1\), \(q=0\) and \(w=1\) on the interval from 0 to 2 with zero end values.

The eigenvalues are \((n\pi/2)^{2}\) and the functions are \(\sin(n\pi x/2)\). The first eigenvalue is \(\pi^{2}/4\), about 2.467. The first function has weighted norm squared equal to 1.

Its integral against the second function is zero, as orthogonality promises.

The weight changes the numbers, not the structure. The general theory promises as much.

## Theorem (Sturm-Liouville eigenfunctions are orthogonal)

In self-adjoint form $(p\,y')'+qy+\lambda wy=0$ on $(a,b)$, with $p>0$, $w>0$ continuous and separated boundary conditions, all eigenvalues are real, eigenvalues are simple, and eigenfunctions belonging to distinct eigenvalues are orthogonal with weight $w$: $\int_a^b y_ny_mw\,dx=0$ for $n\ne m$.

## Proof

Write the operator as $Ly=-(p y')'-qy$, so the equation is $Ly=\lambda wy$. Green's identity gives $\int_a^b(y_mLy_n-y_nLy_m)dx=\left[p(y_my_n'-y_ny_m')\right]_a^b$, and the right side vanishes under the boundary conditions. Substituting $Ly=\lambda wy$ turns the left side into $(\lambda_n-\lambda_m)\int y_ny_mw\,dx$. Taking $m=n$ with complex conjugates shows each $\lambda_n$ equals its own conjugate, so it is real; taking $n\ne m$ shows the integral vanishes. Simplicity follows because a second independent solution of a second-order equation cannot also satisfy the same two boundary conditions.

## Worked example

For $y''+\lambda y=0$ on $(0,1)$ with $y(0)=y(1)=0$, verify the first two eigenfunctions are orthogonal.

**Step 1.** Here $p=1$, $q=0$, $w=1$, and $\lambda_n=n^2\pi^2$ with $y_n=\sin n\pi x$.

**Step 2.** $\int_0^1\sin(\pi x)\sin(2\pi x)dx=\tfrac12\int_0^1\left[\cos(\pi x)-\cos(3\pi x)\right]dx$.

**Step 3.** Each cosine integrates to zero over a whole number of periods on $[0,1]$, so the value is $0$.

**Answer.** $y_1$ and $y_2$ are orthogonal, and $\|y_1\|^2=\int_0^1\sin^2\pi x\,dx=\tfrac12$.

**Check.** $\lambda_1=\pi^2$ and $\lambda_2=4\pi^2$ are distinct, so orthogonality is exactly what the theorem predicts; the norm $\tfrac12$ normalises the basis.

### Common mistake

Dropping the weight. Orthogonality is with respect to $w$, so for Legendre's equation ($w=1$) and for Bessel's equation ($w=x$) the integrals differ; using the unweighted integral for a weighted problem destroys the orthogonality on which the expansion coefficients depend.
