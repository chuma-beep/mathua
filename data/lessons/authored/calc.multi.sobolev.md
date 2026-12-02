# Sobolev spaces

A Sobolev space collects functions whose weak derivatives up to a given order lie in \(L^{2}\).

## The Sobolev norm

The norm on \(H^{k}\) is the square root of the sum of the squared \(L^{2}\) norms of all derivatives of order at most \(k\).

Order zero is plain \(L^{2}\). The space is complete in that norm. The count of terms grows with the number of variables. On the unit interval the constant function 1 has norm 1 at every order.

## Embedding into continuous functions

A function in \(H^{s}\) on \(n\)-dimensional space is continuous when \(s\) exceeds \(n/2\).

In one dimension \(H^{1}\) sits inside the continuous functions, since 1 exceeds 0.5. In three dimensions \(H^{2}\) is enough, since 2 exceeds 1.5, while \(H^{1}\) is not.

At the borderline the embedding fails, which is why the inequality is strict.

## A worked norm

Take \(u(x)=x\) on the interval from 0 to 1.

The squared \(L^{2}\) norm is the integral of \(x^{2}\), which is \(1/3\), while the derivative 1 contributes 1. The \(H^{1}\) norm is then \(2/\sqrt{3}\), about 1.1547.

For \(u(x)=x^{2}\) the contributions are \(1/5\) and \(4/3\), so the norm squared is \(23/15\), about 1.5333.

Higher order means more control. That control buys continuity.

## Theorem (the Sobolev space $W^{1,p}$ and the $L^p$ bound on the gradient)

For $1\le p\le\infty$, $W^{1,p}(\Omega)=\{u\in L^p:\partial_iu\in L^p\text{ weakly}\}$ is a Banach
space under $\|u\|_{1,p}=\|u\|_p+\sum_i\|\partial_iu\|_p$; for $p=2$ it is the Hilbert space
$H^1$. On a bounded interval $W^{1,1}\subset C^0$ up to a continuous representative, and on
$\mathbb{R}^n$ with $p<n$ the Sobolev inequality gives $\|u\|_{p^*}\le C\|\nabla u\|_p$ with
$p^*=np/(n-p)$.

## Proof (sketch of completeness)

Take a Cauchy sequence in $\|\cdot\|_{1,p}$. Both $u_k$ and $\partial_iu_k$ are Cauchy in $L^p$,
which is complete, so $u_k\to u$ and $\partial_iu_k\to v_i$ in $L^p$. Passing to the defining
identity $\int u_k\partial_i\varphi=-\int\partial_iu_k\varphi$ and using Hölder shows $v_i$ is the
weak derivative of $u$, so the limit lies in $W^{1,p}$.

## Worked example

Decide whether $u(x)=|x|^{1/2}$ lies in $H^1(-1,1)$.

**Step 1.** $u\in L^2$: $\int_{-1}^{1}|x|dx=1<\infty$.

**Step 2.** Away from $0$, $u'=\frac{1}{2}|x|^{-1/2}\operatorname{sign}x$.

**Step 3.** $\int_{-1}^{1}(u')^2dx=\frac14\int_{-1}^{1}|x|^{-1}dx$, which diverges at $0$.

**Answer.** $u\notin H^1(-1,1)$: the function is too singular at the origin.

**Check.** Compare $u=|x|$: there $u'=\operatorname{sign}x$ is bounded, so $\int(u')^2=2<\infty$ and
$|x|\in H^1$. The exponent $1/2$ is precisely the borderline that fails.

### Common mistake

Thinking $u\in L^2$ and $u$ continuous imply $u\in H^1$. Continuity says nothing about the size
of the derivative near a singularity.
