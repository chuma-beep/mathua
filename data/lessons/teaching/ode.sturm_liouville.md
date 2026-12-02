# Sturm-Liouville Theory

**Sturm-Liouville:** $(py')' + (\lambda w - q)y = 0$ with separated boundary conditions. The operator is self-adjoint under the weight $w$: real eigenvalues $\lambda_n$, $w$-orthogonal eigenfunctions, discrete spectrum, complete basis.

## Worked: modes of y'' + λy = 0

Solve $y'' + \lambda y = 0$ with $y(0) = y(\pi) = 0$:
1. General solution: $y = A\cos(\sqrt{\lambda}\,x) + B\sin(\sqrt{\lambda}\,x)$.
2. $y(0) = 0$ kills the cosine: $A = 0$.
3. $y(\pi) = B\sin(\sqrt{\lambda}\,\pi) = 0$ with $B \neq 0$ forces $\sqrt{\lambda} = n$, so $\lambda_n = n^2$ with eigenfunction $\sin(nx)$.

So the boundary pins quantize $\lambda$: only squares $1, 4, 9, \dots$ resonate.

## Worked: orthogonality of sin x and sin 2x

Check $\int_0^{\pi} \sin x \sin 2x \, dx$:
1. Product to sum: $\sin x \sin 2x = (\cos x - \cos 3x)/2$.
2. Integrate: $[\sin x/1 - \sin 3x/3]_0^{\pi} / 2 = 0$.
3. So distinct modes are orthogonal, the $w = 1$ inner product kills cross terms.

So eigenfunction expansion works exactly like a Fourier series: project, then sum.

## Self-adjoint spectrum

Self-adjointness makes every eigenvalue real and eigenfunctions for distinct eigenvalues orthogonal. On a finite interval with separated conditions the spectrum is an infinite discrete ladder $\lambda_1 < \lambda_2 < \cdots$, complete enough to expand any reasonable function, Legendre's equation ($p = 1 - x^2$) is the classic member.

## Theorem (Sturm–Liouville eigenvalues)

For $-(p y')'+qy=\lambda wy$ on $(a,b)$ with $p>0$, $w>0$ and separated boundary conditions, the eigenvalues are real, simple and form an increasing sequence $\lambda_1<\lambda_2<\cdots\to\infty$, and eigenfunctions for distinct eigenvalues are orthogonal with weight $w$.

## Proof

Integrating $y_2\cdot$equation$(y_1)$ minus $y_1\cdot$equation$(y_2)$ over $[a,b]$ gives $(\lambda_1-\lambda_2)\int w y_1y_2=\bigl[p(y_1'y_2-y_1y_2')\bigr]_a^b$. The boundary term vanishes under the boundary conditions, so distinct eigenvalues force orthogonality, and taking $y_2=\overline{y_1}$ with $\lambda$ complex shows $\lambda=\overline\lambda$: all eigenvalues are real. Simplicity and the accumulation at infinity follow from the oscillation count of the associated fundamental solution.

## Worked example

Solve $-y''=\lambda y$ on $(0,1)$ with $y(0)=y(1)=0$.

**Step 1.** For $\lambda=k^2>0$, $y=A\cos kx+B\sin kx$ with $y(0)=0$ giving $A=0$.

**Step 2.** $y(1)=B\sin k=0$ forces $k=n\pi$ for $n\ge1$; $\lambda\le0$ gives no nonzero solution.

**Step 3.** Then $\int_0^1\sin n\pi x\sin m\pi x\,dx=0$ for $n\neq m$ and $\tfrac12$ for $n=m$.

**Answer.** $\lambda_n=n^2\pi^2$ with eigenfunctions $\sin n\pi x$, orthonormal after scaling by $\sqrt2$.

**Check.** For $n=1$, $-(\sin\pi x)''=\pi^2\sin\pi x=\lambda_1y$ and both endpoints vanish.

### Common mistake

Treating the weight as 1 without checking it. When $w\neq1$ the orthogonality integral is $\int w y_ny_m$, and forgetting $w$ makes the computed norms wrong.
