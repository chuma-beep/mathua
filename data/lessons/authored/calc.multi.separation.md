# Separation of variables

Separation of variables turns a partial differential equation into ordinary equations by assuming a product solution.

## Splitting the variables

Write \(u(t,x)=T(t)X(x)\) for \(u_{t}=u_{xx}\), which gives \(T'X=TX''\) on substitution.

Dividing by \(TX\) puts each variable on its own side, so both sides equal a constant, written \(-\lambda\). The result is \(T'=-\lambda T\) and \(X''=-\lambda X\). The sign of the constant decides whether the factors oscillate or decay.

For \(\lambda=4\) the time factor is \(e^{-4t}\), which falls to 0.5 at \(t=(\ln 2)/4\), about 0.1733.

## Boundary conditions

The end values of \(u\) become conditions on \(X\), so on the interval from 0 to \(\pi\) we need \(X(0)=X(\pi)=0\).

Only special values of \(\lambda\) allow a nonzero solution. They are the squares \(n^{2}\). The matching functions are \(\sin nx\).

The first three are 1, 4 and 9, with functions \(\sin x\), \(\sin 2x\) and \(\sin 3x\).

## The separated solutions

Each pair gives a solution \(e^{-n^{2}t}\sin nx\). Any sum of them solves the equation.

Take the term with \(n=1\) and coefficient 3. At \(t=\ln 2\) the exponential is 0.5. At \(x=\pi/2\) the sine is 1, so the value is 1.5.

Separation gives the building blocks. A Fourier series chooses the mixture. The first term decays slowest, so it dominates after a while.

## Theorem (separation of variables on an interval)

For $u_t=u_{xx}$ on $0<x<L$ with $u(0,t)=u(L,t)=0$, every solution that is a product $u=X(x)T(t)$ has $X''/X=T'/T=-\lambda$, so $\lambda=\lambda_n=(n\pi/L)^2$, $X_n=\sin(n\pi x/L)$ and $T_n=e^{-\lambda_nt}$. The general solution is $\sum c_nX_nT_n$, with $c_n$ the sine coefficients of the initial data.

## Proof

Equating the two sides of $X''T=XT'$ after division by $XT$ gives a function of $x$ equal to a function of $t$, hence both equal a constant $-\lambda$. The boundary conditions force $X(0)=X(L)=0$, and $X''=-\lambda X$ with those conditions has a nonzero solution only for $\lambda=(n\pi/L)^2$ with $X=\sin(n\pi x/L)$; $\lambda\le0$ gives no nonzero solution satisfying both ends. Superposition is valid by linearity, and completeness of the sine system lets the coefficients be matched to any square-integrable initial data.

## Worked example

Solve $u_t=u_{xx}$ on $(0,1)$ with zero ends and $u(x,0)=\sin 2\pi x$.

**Step 1.** The data is already one eigenfunction, with $n=2$ and $L=1$.

**Step 2.** $\lambda_2=(2\pi)^2=4\pi^2$, so $T_2=e^{-4\pi^2t}$.

**Step 3.** Hence $u(x,t)=e^{-4\pi^2t}\sin 2\pi x$.

**Answer.** $u(x,t)=e^{-4\pi^2 t}\sin 2\pi x$, decaying to zero.

**Check.** $u_t=-4\pi^2u$ and $u_{xx}=-(2\pi)^2u=-4\pi^2u$, so the equation holds; $u(0,t)=u(1,t)=0$ and $u(x,0)=\sin2\pi x$.

### Common mistake

Matching the initial data to eigenfunctions of the wrong interval. With ends at $0$ and $L$ the eigenvalues are $(n\pi/L)^2$; using $n\pi$ with $L\ne1$ gives the wrong decay rate and violates the boundary conditions.
