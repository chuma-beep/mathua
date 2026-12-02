# Laurent Series

**Laurent series:** For $f$ analytic on an annulus $r<|z-z_0|<R$, the expansion $f(z)=\sum a_n(z-z_0)^n$ runs over all integers $n$, negative included. The negative-power part is the principal part; its $a_{-1}$ coefficient is the residue.

## Worked: one over z is its own Laurent series

Expand $f(z)=1/z$ at 0:
1. Write $f(z)=z^{-1}$: a single power, already of Laurent form.
2. Read the coefficients: $a_{-1}=1$ and every other $a_n=0$.
3. Split the parts: principal part $1/z$, regular part 0.

So a pole shows finite principal part: finitely many negative powers means a pole, and the pole order is the most negative exponent present.

## Worked: one over z squared has residue zero

Expand $f(z)=1/z^2$ at 0:
1. Write $f(z)=z^{-2}+0 \cdot z^{-1}$: the $z^{-1}$ slot is empty.
2. Read the residue: $a_{-1}=0$.
3. Conclude $\oint_{|z|=1} dz/z^2=0$: no $z^{-1}$ term, no integral.

So the residue is exactly $a_{-1}$: integrating term by term kills every power except $z^{-1}$.

## Worked: exponential of one over z is essential

Expand $f(z)=e^{1/z}$ at 0:
1. Substitute $w=1/z$ into $e^w=1+w+w^2/2+\cdots$.
2. Get $1+z^{-1}+z^{-2}/2+z^{-3}/6+\cdots$: negative powers never stop.
3. Conclude the singularity is essential, with $a_{-1}=1$.

So infinite principal part means essential singularity: near one, $f$ attains nearly every value infinitely often, unlike poles which simply blow up.

## Theorem (Laurent expansion)

If $f$ is analytic on the annulus $r < |z-a| < R$, then
$$f(z) = \sum_{n=-\infty}^{\infty} c_n (z-a)^n, \qquad c_n = \frac{1}{2\pi i}\oint_{|\zeta - a| = \rho}\frac{f(\zeta)}{(\zeta-a)^{n+1}}\,d\zeta$$
for any $\rho$ with $r < \rho < R$, and the series converges uniformly on compact subsets of the annulus.

## Proof

Split $f = f_+ + f_-$ using a cut annulus and Cauchy's formula on each boundary circle. For the outer circle the kernel expands as a geometric series in $(z-a)/(\zeta-a)$ giving non-negative powers, and for the inner circle as a series in $(\zeta-a)/(z-a)$ giving negative powers. Uniform convergence on compact subsets follows from the geometric bound $|\zeta - a|/|z-a| \le q < 1$, and the coefficient integral is independent of $\rho$ by Cauchy–Goursat applied to the annulus between two radii.

## Worked example

Find the Laurent series of $f(z) = \dfrac{1}{z(z-1)}$ on $1 < |z| < \infty$ and identify the residue at infinity structure.

**Step 1.** Partial fractions: $\dfrac{1}{z(z-1)} = \dfrac{1}{z-1} - \dfrac{1}{z}$.

**Step 2.** On $|z| > 1$, $\dfrac{1}{z-1} = \dfrac{1}{z}\cdot\dfrac{1}{1 - 1/z} = \sum_{n\ge1} z^{-n}$.

**Step 3.** So $f(z) = \sum_{n\ge2} z^{-n} = z^{-2} + z^{-3} + \cdots$.

**Answer.** $f(z) = \sum_{n=2}^{\infty} z^{-n}$ for $|z|>1$, with all non-negative coefficients zero.

**Check.** At $z = 2$ the series is $\sum_{n\ge2}2^{-n} = 1/2$, and $f(2) = 1/(2\cdot1) = 1/2$.

### Common mistake

Using the Taylor expansion $1/(1-z) = \sum z^n$ outside the unit disc. It diverges there; the annulus decides which geometric ratio is small, and that choice determines the sign of the exponents.
