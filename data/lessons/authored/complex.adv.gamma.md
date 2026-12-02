# The complex gamma function

The gamma function extends the factorial to the complex plane. It is meromorphic with simple poles at the nonpositive integers.

## Evaluate the gamma function

For a positive integer n, Gamma of n is n minus 1 factorial. The functional equation Gamma of z plus 1 equals z Gamma of z extends the values. The reflection formula relates Gamma of z and Gamma of 1 minus z.

## Use the reflection formula

The formula is Gamma of z Gamma of 1 minus z equals pi over sine of pi z. It gives values in the left half-plane from values in the right half-plane. The sine zeros produce the poles.

## Locate the poles

The poles are at 0, minus 1, minus 2 and so on. Each pole is simple. The order of the pole at minus k is one.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (the functional equation and special values of $\Gamma$)

The gamma function satisfies $\Gamma(z+1)=z\Gamma(z)$ for $\operatorname{Re}z>0$, hence $\Gamma(n)=(n-1)!$ for positive integers $n$, and the reflection formula
$$ \Gamma(z)\Gamma(1-z)=\frac{\pi}{\sin \pi z}. $$

## Proof

Integrating $\Gamma(z+1)=\int_0^\infty t^{z}e^{-t}\,dt$ by parts with $u=t^z$, $dv=e^{-t}dt$ gives boundary term zero and $\Gamma(z+1)=z\int_0^\infty t^{z-1}e^{-t}dt=z\Gamma(z)$. Induction from $\Gamma(1)=\int_0^\infty e^{-t}dt=1$ gives $\Gamma(n)=(n-1)!$. The reflection formula is proved by evaluating the beta integral $B(z,1-z)=\Gamma(z)\Gamma(1-z)$ through the substitution $t=u/(1+u)$, which turns it into $\int_0^\infty u^{z-1}/(1+u)\,du$, and computing that contour integral by residues to get $\pi/\sin\pi z$.

## Worked example

Find $\Gamma(1/2)$ and $\Gamma(5/2)$.

**Step 1.** Reflection at $z=1/2$: $\Gamma(1/2)^2=\pi/\sin(\pi/2)=\pi$, so $\Gamma(1/2)=\sqrt\pi$ (positive because the integral is positive).

**Step 2.** Functional equation: $\Gamma(3/2)=\frac12\Gamma(1/2)=\frac{\sqrt\pi}{2}$ and $\Gamma(5/2)=\frac32\Gamma(3/2)=\frac{3\sqrt\pi}{4}$.

**Answer.** $\Gamma(1/2)=\sqrt\pi\approx1.7725$ and $\Gamma(5/2)=\frac{3\sqrt\pi}{4}\approx1.3293$.

**Check.** $\Gamma(5/2)=\frac32\cdot\frac12\cdot\Gamma(1/2)=\frac{3}{4}\sqrt\pi$, matching; numerically $1.3293$ lies between $\Gamma(2)=1$ and $\Gamma(3)=2$, as interpolation of a convex function requires.

### Common mistake

The functional equation shifts by one, not by $z$: $\Gamma(z+1)=z\Gamma(z)$, so $\Gamma(2.5)=1.5\Gamma(1.5)$, not $2.5\Gamma(1.5)$. Another trap is the domain: $\Gamma$ has simple poles at $0,-1,-2,\dots$ with residues $(-1)^n/n!$, so $\Gamma(0)$ is undefined rather than infinite in the ordinary sense.
