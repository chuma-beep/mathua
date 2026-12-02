# Residues and the Residue Theorem

**Residue:** For $f$ with an isolated singularity at $z_0$, $\operatorname{Res}(f,z_0)$ is the coefficient $a_{-1}$ of $(z-z_0)^{-1}$ in its Laurent expansion. The residue theorem says $\oint_C f(z)\,dz=2\pi i$ times the sum of the residues inside $C$.

## Worked: residue of one over z

Find $\operatorname{Res}(1/z,0)$:
1. Write the Laurent series at 0: $f(z)=z^{-1}$ is already a Laurent expansion.
2. Read the coefficient of $z^{-1}$: it is $a_{-1}=1$.
3. Conclude $\operatorname{Res}(f,0)=1$.

So a simple pole shows its residue directly: for $f=g/h$ with a simple zero of $h$ at $z_0$, $\operatorname{Res}(f,z_0)=g(z_0)/h'(z_0)$.

## Worked: residue of one over z squared

Find $\operatorname{Res}(1/z^2,0)$:
1. Write the Laurent series at 0: $f(z)=z^{-2}+0 \cdot z^{-1}$.
2. Read the coefficient of $z^{-1}$: it is $a_{-1}=0$.
3. Conclude $\operatorname{Res}(f,0)=0$, so $\oint_{|z|=1} dz/z^2=0$.

So higher poles can hide a zero residue: only the $z^{-1}$ coefficient survives integration, since every other power has an antiderivative.

## Worked: closing the contour on one over z

Evaluate $\oint_{|z|=1} dz/z$ by residues:
1. List interior singularities: one simple pole at 0 with residue 1.
2. Sum the residues: the total is 1.
3. Multiply by $2\pi i$: the integral is $2\pi i \cdot 1=2\pi i$.

So contour integration becomes algebra: sum the enclosed residues and multiply by $2\pi i$.

## Theorem (residue as a Laurent coefficient)

Let $f$ be analytic on $0<|z-z_0|<R$ with Laurent expansion $\sum_{n\in\mathbb{Z}}a_n(z-z_0)^n$. Then
$$ \operatorname{Res}(f,z_0)=a_{-1}=\frac{1}{2\pi i}\oint_{|z-z_0|=\rho}f(z)\,dz $$
for every $0<\rho<R$.

## Proof

The Laurent series converges uniformly on the circle $|z-z_0|=\rho$, so the integral may be taken term by term. For $n\ne-1$,
$$ \oint (z-z_0)^n\,dz=\rho^{n+1}\int_0^{2\pi}e^{i(n+1)t}\,dt=0 $$
because the integral of $e^{ikt}$ over a full period vanishes for non-zero integer $k$. For $n=-1$ the integrand is $1/(z-z_0)$, whose integral is $\rho^{-1}\cdot\rho\cdot2\pi i=2\pi i$. Dividing by $2\pi i$ leaves exactly $a_{-1}$.

## Worked example

Find the residue at $0$ of $f(z)=e^{2z}/z^3$.

**Step 1.** Expand the exponential: $e^{2z}=1+2z+\frac{(2z)^2}{2}+\frac{(2z)^3}{6}+\cdots=1+2z+2z^2+\frac{4}{3}z^3+\cdots$.

**Step 2.** Divide by $z^3$: $f(z)=z^{-3}+2z^{-2}+2z^{-1}+\frac{4}{3}+\cdots$.

**Step 3.** Read off $a_{-1}=2$.

**Answer.** $\operatorname{Res}(f,0)=2$.

**Check.** Integrate over $|z|=1$: $\oint f\,dz=2\pi i\cdot2=4\pi i$. The terms $z^{-3}$ and $z^{-2}$ integrate to zero and $\frac43$ integrates to zero, so only the $z^{-1}$ term contributes, confirming the value.

### Common mistake

The residue is the coefficient of $z^{-1}$, not the value of the function at the pole or the coefficient of the highest negative power. For $f(z)=1/z^5$ the Laurent coefficient $a_{-5}=1$ looks prominent, but $a_{-1}=0$, so the residue is $0$ and the integral over any small circle vanishes, even though $f$ blows up violently there.
