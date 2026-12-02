# Contour Integration

**Contour integral:** The integral $\int_C f(z)\,dz$ follows a curve $C$ in the plane. For analytic $f$ on a simply connected domain every closed-loop integral is 0; otherwise the residue theorem converts it into $2\pi i$ times enclosed residues.

## Worked: integral of one over z around the unit circle

Evaluate $\oint_{|z|=1} dz/z$ by parametrization $z=e^{it}$:
1. Substitute: $dz=i e^{it}\,dt$, so $dz/z=i\,dt$.
2. Integrate $t$ from 0 to $2\pi$: the integral is $2\pi i$.
3. Match residues: one interior pole of residue 1 gives $2\pi i \cdot 1$.

So the direct computation agrees with the residue theorem; deforming the loop without crossing the pole keeps the same value.

## Worked: integral of one over z squared is zero

Evaluate $\oint_{|z|=1} dz/z^2$ the same way:
1. Substitute: $dz/z^2=i e^{-it}\,dt$.
2. Integrate $t$ from 0 to $2\pi$: $e^{-it}$ averages to 0.
3. Match residues: $a_{-1}=0$ at the double pole, so the theorem gives 0.

So not every singularity contributes: $1/z^2$ has antiderivative $-1/z$ away from 0, and closed loops of derivatives integrate to 0.

## Worked: ML bound for z squared on the unit circle

Bound $\oint_{|z|=1} z^2\,dz$ without computing it:
1. Take the supremum: $|z^2|=1$ on $|z|=1$, so $M=1$.
2. Measure the loop: the unit circle has length $L=2\pi$.
3. Multiply: the integral is at most $M \cdot L=2\pi$ in modulus (it is exactly 0).

So the ML estimate $|\oint_C f| \le M \cdot L$ gives a quick ceiling: supremum of $|f|$ times the length of the path.

## Theorem (path independence from a primitive)

If $f$ is continuous on a domain $\Omega$ and has a primitive $F$ there (that is $F' = f$), then for any piecewise smooth curve $\gamma$ from $z_0$ to $z_1$ in $\Omega$,
$$\int_\gamma f(z)\,dz = F(z_1) - F(z_0).$$
In particular the integral over a closed curve vanishes.

## Proof

Parametrise $\gamma$ by $z(t)$, $t \in [0,1]$. Then
$$\frac{d}{dt}F(z(t)) = F'(z(t))\,z'(t) = f(z(t))\,z'(t),$$
so by the fundamental theorem of calculus
$$\int_\gamma f\,dz = \int_0^1 f(z(t))z'(t)\,dt = F(z(1)) - F(z(0)).$$
A closed curve has $z(1) = z(0)$.

## Worked example

Compute $\displaystyle\int_\gamma z^2\,dz$ where $\gamma$ runs from $0$ to $1+i$.

**Step 1.** A primitive is $F(z) = z^3/3$.

**Step 2.** $(1+i)^2 = 2i$, so $(1+i)^3 = (1+i)\cdot 2i = -2 + 2i$.

**Step 3.** The integral is $(-2+2i)/3 = -\tfrac23 + \tfrac23 i$.

**Answer.** $-\tfrac{2}{3} + \tfrac{2}{3}i$.

**Check.** Take the straight path $z(t) = t(1+i)$, $t\in[0,1]$: $\int_0^1 t^2(1+i)^2(1+i)\,dt = (1+i)^3/3$, the same value.

### Common mistake

Assuming every analytic-looking integrand has a primitive. $\bar z$ is continuous but $\oint_{|z|=1}\bar z\,dz = \int_0^{2\pi} e^{-i\theta} i e^{i\theta}d\theta = 2\pi i \ne 0$, so no primitive exists on the punctured plane.
