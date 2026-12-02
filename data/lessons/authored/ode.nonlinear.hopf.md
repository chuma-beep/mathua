# The Hopf bifurcation

A Hopf bifurcation occurs when a pair of complex eigenvalues crosses the imaginary axis. A steady state then gives way to a small limit cycle whose amplitude grows from zero.

## The critical parameter

The bifurcation happens at the parameter value where the eigenvalue pair reaches the imaginary axis. Below that value the steady state is stable and above it the cycle appears.

## The frequency

At the crossing the imaginary part gives the angular frequency of the new cycle. For a linear part with squared frequency \(k\), the frequency itself is \(\sqrt{k}\).

## The amplitude

Just past the bifurcation the cycle amplitude grows like the square root of the distance from the critical parameter. The squared amplitude is therefore proportional to that distance.

To check your understanding, locate the imaginary crossing, read the imaginary part and measure the parameter gap.

A Hopf bifurcation trades a steady state for a limit cycle.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Hopf bifurcation)

Suppose $x'=F(x,\mu)$ has an equilibrium at $0$ with linearisation having eigenvalues $\alpha(\mu)\pm i\beta(\mu)$, that $\alpha(\mu_0)=0$, $\beta(\mu_0)\neq0$, and $\alpha'(\mu_0)\neq0$. Then a branch of periodic orbits emerges at $\mu_0$, supercritical (stable) when the first Lyapunov coefficient is negative.

## Proof

Write the system in polar-like normal form and average over the fast phase. The averaged radial equation is $\dot r=\alpha(\mu)r+a r^3+O(r^5)$ with $a$ the Lyapunov coefficient. For $a<0$ a stable root $r^2=-\alpha/a$ exists for $\alpha>0$ and grows like $\sqrt{\mu-\mu_0}$, giving a small stable cycle; for $a>0$ the cycle is unstable and coexists with the stable origin.

## Worked example

$x'=\mu x-y-x(x^2+y^2)$, $y'=x+\mu y-y(x^2+y^2)$.

**Step 1.** In polar form $\dot r=\mu r-r^3$, $\dot\theta=1$.

**Step 2.** For $\mu>0$ the stable radius is $r=\sqrt\mu$; for $\mu\le0$ only $r=0$.

**Answer.** Supercritical Hopf at $\mu=0$ with amplitude $\sqrt\mu$ and period $2\pi$.

**Check.** At $\mu=0.04$, $r=0.2$; linearising in $r$ about $0.2$ gives $\dot r\approx-0.08(r-0.2)$, stable.

### Common mistake

Assuming every eigenvalue crossing produces a cycle. If the Lyapunov coefficient is positive the origin repels and the only nearby invariant set is an unstable cycle, so the observed behaviour does not settle into oscillation.
