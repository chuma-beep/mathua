# Residues at simple poles

The **residue** of a function at a pole is the coefficient of \((z - z_0)^{-1}\) in its Laurent series there. At a **simple pole**, one where that term is the most singular, the coefficient has a one-line formula: \(\operatorname{Res}(f, z_0) = \lim_{z\to z_0} (z - z_0)f(z)\).

## The limit formula

If \(f(z) = \frac{g(z)}{z - z_0}\) with \(g\) analytic and nonzero at \(z_0\), then multiplying by \(z - z_0\) leaves \(g(z)\), and the limit is \(g(z_0)\). That is the residue.

The formula requires the pole to be simple: if \(f\) has \(1/(z-z_0)^2\), multiplying by \(z-z_0\) still leaves a pole and the limit does not exist.

## Why simple poles are easy

The residue is the coefficient that survives the residue theorem's integral, so computing it is the step that turns a contour integral into arithmetic. For a simple pole no series expansion is needed, only a substitution.

For a rational function \(\frac{P(z)}{Q(z)}\) with a simple zero of \(Q\) at \(z_0\), the residue is \(\frac{P(z_0)}{Q'(z_0)}\), which is the same limit in quotient form.

## A worked residue

Take \(f(z) = \frac{5z+i}{z - (1+i)}\), which has a simple pole at \(z_0 = 1+i\). The residue is the numerator at \(z_0\): \(5(1+i) + i = 5 + 6i\).

The check is the definition: \((z - (1+i))f(z) = 5z + i\) everywhere except at the pole, and its limit there is \(5 + 6i\).

## Theorem (residue at a simple pole)

Let $f=g/h$ where $g,h$ are analytic near $z_0$, $g(z_0)\ne0$, $h(z_0)=0$ and $h'(z_0)\ne0$. Then $z_0$ is a simple pole and
$$ \operatorname{Res}(f,z_0)=\frac{g(z_0)}{h'(z_0)}. $$

## Proof

Since $h$ has a simple zero, $h(z)=(z-z_0)\psi(z)$ with $\psi$ analytic and $\psi(z_0)=h'(z_0)\ne0$. Then
$$ f(z)=\frac{g(z)}{\psi(z)}\cdot\frac{1}{z-z_0}, $$
where $g/\psi$ is analytic near $z_0$ with value $g(z_0)/h'(z_0)$. This is the Laurent expansion whose $z^{-1}$ coefficient is that value, so the residue is $g(z_0)/h'(z_0)$.

## Worked example

Find the residue of $f(z)=\dfrac{z+1}{z^2+1}$ at $z=i$.

**Step 1.** Here $g=z+1$ and $h=z^2+1$; $h(i)=0$ and $h'(z)=2z$, so $h'(i)=2i\ne0$: a simple pole.

**Step 2.** $g(i)=1+i$.

**Step 3.** Residue $=\dfrac{1+i}{2i}$. Multiply numerator and denominator by $-i$: $\dfrac{(1+i)(-i)}{2}=\dfrac{1-i}{2}$.

**Answer.** $\operatorname{Res}(f,i)=\dfrac{1-i}{2}$.

**Check.** Factor $z^2+1=(z-i)(z+i)$ and write $f=\dfrac{(z+1)/(z+i)}{z-i}$; at $z=i$ the analytic factor is $\dfrac{1+i}{2i}=\dfrac{1-i}{2}$, matching.

### Common mistake

The formula requires a simple pole; applying it at a double pole silently gives a wrong number. For $f(z)=1/(z-1)^2$ we have $g=1$, $h=(z-1)^2$, and $h'(1)=0$, so the formula is undefined; the residue is in fact $0$ because the Laurent expansion is $(z-1)^{-2}$ with no $z^{-1}$ term.
