# Eigenfunction expansions

Sturm-Liouville problems supply a complete orthogonal family, so a boundary-value solution is a sum of eigenfunctions. The coefficients come from integrating the data against each eigenfunction.

## The zeros

On an interval of length \(L\), the \(n\)-th sine eigenfunction has \(n-1\) interior zeros. Counting zeros is a quick way to identify which mode a plot shows.

## The coefficients

A truncated expansion with \(N\) terms has \(N\) coefficients. Each coefficient is an inner product of the data with its eigenfunction, divided by the norm of that eigenfunction.

## The norm

For \(\sin(n\pi x/L)\) on \([0,L]\), the integral of the square is \(L/2\). That constant normalises every coefficient and never depends on \(n\).

To check your understanding, count interior zeros, count the terms and square the sine.

A boundary-value solution is a sum of orthogonal eigenfunctions.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Dirichlet eigenvalues on an interval)

The problem $-y''=\lambda y$ on $(0,L)$ with $y(0)=y(L)=0$ has eigenvalues $\lambda_n=(n\pi/L)^2$, $n=1,2,\dots$, with eigenfunctions $\sin(n\pi x/L)$; there are no others, and each eigenvalue is simple.

## Proof

For $\lambda\le0$ every solution is a combination of real exponentials or a linear function, and the two boundary conditions force the zero solution, so no non-positive eigenvalue exists. For $\lambda=k^2>0$, $y=A\cos kx+B\sin kx$; $y(0)=0$ gives $A=0$, and $y(L)=0$ gives $B\sin kL=0$, so $kL=n\pi$. Two independent eigenfunctions cannot share an eigenvalue because a second-order equation has a two-dimensional solution space spanned by $\cos$ and $\sin$, and both conditions cut it to one dimension.

## Worked example

Take $L=1$, $n=3$.

**Step 1.** $\lambda_3=9\pi^2\approx88.826$.

**Step 2.** The eigenfunction is $\sin3\pi x$, with two interior zeros at $x=1/3,2/3$.

**Step 3.** Normalising, $\int_0^1\sin^23\pi x\,dx=\tfrac12$, so the unit eigenfunction is $\sqrt2\sin3\pi x$.

**Answer.** $\lambda_3=9\pi^2$, eigenfunction $\sin3\pi x$.

**Check.** $-y''=9\pi^2\sin3\pi x=\lambda_3y$, and $y(0)=y(1)=0$.

### Common mistake

Using $\cos$ eigenfunctions for Dirichlet data. Those belong to the Neumann problem, where the boundary derivative vanishes instead.
