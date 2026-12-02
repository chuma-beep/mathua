# Weak solutions of elliptic problems

A weak solution satisfies the equation after multiplication by a test function and integration by parts.

## The weak formulation

For \(-\Delta u=f\) with zero boundary values the weak form asks that the integral of \(\nabla u\cdot\nabla v\) equals the integral of \(fv\), for every test \(v\) vanishing on the boundary.

The derivatives fall on the test function, so less regularity is needed. Every classical solution satisfies the identity, so on the unit interval with \(f=1\) the solution \(x(1-x)/2\) does so.

At the midpoint that solution equals 0.125.

## Existence by Lax-Milgram

The form is bounded and coercive on the Sobolev space with zero boundary values.

Coercivity follows from Poincare's inequality, which bounds the function by its gradient. Lax-Milgram then gives a unique solution for every \(f\), as an abstract minimization of energy.

For the unit interval the energy of \(x(1-x)/2\) is the integral of \((1/2-x)^{2}\), which is \(1/12\).

## A one-dimensional example

Take \(-u''=1\) on the interval from 0 to 1 with zero ends, whose solution is \(x(1-x)/2\).

Check the weak form with \(v=x(1-x)\). The integral of \(u'v'\) is the integral of \((1/2-x)(1-2x)\), which is \(1/6\).

The integral of \(fv\) is also \(1/6\), so the two sides agree.

## Theorem (weak solutions of the Dirichlet problem)

Let $f\in L^2(0,1)$. A function $u\in H^1_0(0,1)$ is a weak solution of $-u''=f$, $u(0)=u(1)=0$
when $\int_0^1u'\varphi'=\int_0^1f\varphi$ for every $\varphi\in H^1_0$. Such a solution exists and
is unique.

## Proof

The bilinear form $a(u,\varphi)=\int u'\varphi'$ is continuous and coercive on $H^1_0$ by the
Poincaré inequality $\|u\|_2\le C\|u'\|_2$, and $\varphi\mapsto\int f\varphi$ is a bounded linear
functional. Lax–Milgram then supplies a unique $u$; testing against $\varphi\in C_c^\infty$ recovers
the classical equation wherever $u$ is smooth.

## Worked example

Solve $-u''=1$ on $(0,1)$ with zero boundary values in the weak sense.

**Step 1.** Guess $u=\frac{x(1-x)}{2}$, which satisfies $u(0)=u(1)=0$ and $u''=-1$.

**Step 2.** Verify the identity: $u'=\frac{1-2x}{2}$, so
$\int_0^1u'\varphi'=\frac12\int_0^1\varphi'-\int_0^1x\varphi' =\frac12\big[\varphi\big]_0^1-\Big(\big[x\varphi\big]_0^1-\int_0^1\varphi\Big)$.

**Step 3.** Boundary terms vanish because $\varphi(0)=\varphi(1)=0$ (test functions in
$H^1_0$), leaving $\int_0^1\varphi$, which is $\int_0^1f\varphi$ with $f=1$.

**Answer.** $u(x)=\frac{x(1-x)}{2}$, with maximum $\frac18$ at $x=\frac12$.

**Check.** $-u''=1$ classically and the boundary values are zero, so the weak and classical
solutions agree.

### Common mistake

Requiring two classical derivatives in the definition. The whole point is that $f$ may only be
$L^2$, so $u$ need not be $C^2$; the identity with test functions replaces pointwise
differentiation.
