# The gamma function and its integral

The gamma function extends the factorial to non-integer arguments through an integral that converges for positive real part.

## The integral definition

The definition is the integral from 0 to infinity of \(t^{z-1}e^{-t}\). The exponential makes the upper end converge. The power makes the lower end converge when the real part of \(z\) is positive.

At \(z=4\) the integrand is \(t^{3}e^{-t}\), whose integral is 6. That matches the factorial of 3.

## The functional equation

Integrating by parts gives \(\Gamma(z+1)=z\Gamma(z)\). The boundary terms vanish at both ends. What remains is the recursion.

With \(\Gamma(1)=1\) the equation gives the factorial at every positive integer, so \(\Gamma(5)=24\). It also continues the function to the left of the origin, where poles appear at the nonpositive integers.

## Values at half-integers

The value at one half is \(\sqrt{\pi}\), about 1.7725. The equation then gives \(\Gamma(3/2)=\sqrt{\pi}/2\), about 0.8862. It also gives \(\Gamma(5/2)=3\sqrt{\pi}/4\), about 1.3293.

Each step multiplies by the previous half-integer. The pattern is a product of odd numbers over a power of 2, times \(\sqrt{\pi}\).

The gamma function is the continuous version of the factorial. Its half-integer values appear in the volumes of spheres and in the beta integral.

## Theorem (the Gamma function and its functional equation)

For $z$ with $\operatorname{Re} z>0$ the integral
$\Gamma(z)=\int_0^\infty t^{z-1}e^{-t}\,dt$ converges absolutely, and
$\Gamma(z+1)=z\Gamma(z)$. Consequently $\Gamma(n+1)=n!$ for every non-negative
integer $n$, and $\Gamma(1/2)=\sqrt{\pi}$.

## Proof

Write $t^{z-1}e^{-t}=t^{\operatorname{Re}z-1}e^{-t}$ in modulus. On $(0,1]$ the
factor $e^{-t}\le 1$, and $\int_0^1 t^{a-1}dt$ converges exactly when $a>0$. On
$[1,\infty)$ we have $t^{a-1}\le C e^{t/2}$ for a constant $C$ depending on $a$,
so the integrand is bounded by $C e^{-t/2}$, which is integrable. Absolute
convergence follows.

For the functional equation, integrate by parts with $u=t^{z}$,
$dv=e^{-t}dt$:
$$ \int_\epsilon^{R} t^{z}e^{-t}dt=\Big[-t^{z}e^{-t}\Big]_\epsilon^{R}
   +z\int_\epsilon^{R}t^{z-1}e^{-t}dt . $$
The boundary term tends to $0$ as $\epsilon\to0$ and $R\to\infty$, because
$t^{z}e^{-t}\to0$ at both ends ($|t^{z}|e^{-t}\le t^{a}e^{-t}/|t|^{0}$ with
$a=\operatorname{Re}z$). Hence $\Gamma(z+1)=z\Gamma(z)$.

Iterating with $\Gamma(1)=\int_0^\infty e^{-t}dt=1$ gives
$\Gamma(n+1)=n!$. For $z=1/2$ substitute $t=s^2$, $dt=2s\,ds$:
$$ \Gamma(1/2)=2\int_0^\infty e^{-s^2}ds=\sqrt{\pi}, $$
the Gaussian integral.

## Worked example

Compute $\Gamma(7/2)$.

**Step 1.** Apply the functional equation until the argument is $1/2$:
$$ \Gamma(7/2)=\frac52\,\Gamma(5/2),\qquad
   \Gamma(5/2)=\frac32\,\Gamma(3/2),\qquad
   \Gamma(3/2)=\frac12\,\Gamma(1/2). $$

**Step 2.** Multiply: $\Gamma(7/2)=\frac52\cdot\frac32\cdot\frac12\sqrt{\pi}$.

**Step 3.** The product is $\frac{15}{8}\sqrt{\pi}$.

**Answer.** $\Gamma(7/2)=\frac{15\sqrt{\pi}}{8}\approx3.3234$.

**Check.** The direct integral is
$\int_0^\infty t^{5/2}e^{-t}dt$, and the recurrence reduces it to
$\frac{15}{8}\int_0^\infty t^{-1/2}e^{-t}dt=\frac{15}{8}\sqrt{\pi}$, because
$t^{5/2}\cdot t^{-1/2}\cdot$ the three shifts account for
$\frac52\cdot\frac32\cdot\frac12$.

### Common mistake

Applying the recurrence in the wrong direction, writing
$\Gamma(z)=z\Gamma(z)$ or $\Gamma(z-1)=z\Gamma(z)$. The correct direction is
$\Gamma(z+1)=z\Gamma(z)$; going down you divide, so
$\Gamma(1/2)=\Gamma(3/2)/(1/2)=2\Gamma(3/2)$. A second error is writing
$\Gamma(z)=z!$ for non-integers; only $\Gamma(n+1)=n!$ holds.
