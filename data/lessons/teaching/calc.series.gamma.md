# The Gamma Function

**Gamma function:** the extension of the factorial to arguments other than the nonnegative integers, defined by an integral and satisfying the recurrence that shifts the argument by one.

## The definition and the recurrence

The gamma function is defined for positive arguments by an integral of the exponential of negative t times t raised to one less than the argument. Integrating by parts once shows that the gamma function of the argument plus one equals the argument times the gamma function of the argument, which is the factorial recurrence. Since the gamma function of one is one, the recurrence gives the gamma function of a positive integer as the factorial of one less than that integer.

## Extending past the integers

The recurrence can be run backwards to define the gamma function at other arguments and to identify its poles. The value at one half is the square root of pi, obtained from the Gaussian integral, and the recurrence then gives the value at every half-integer. The reflection formula connects the values at an argument and at one minus that argument, and the duplication formula relates the value at twice an argument to the values at the argument and the argument plus one half. These identities make the function computable far beyond the integers.

## Why it appears

The gamma function turns up whenever a factorial is generalised: the beta function is a ratio of gamma values, the volume of a ball in many dimensions is a power divided by a gamma value, and the normalisation of the normal and chi-squared distributions uses it. The Cauchy integral formula and the binomial coefficients with a real top also express themselves through it. Reading a factorial-like coefficient as a gamma ratio is the standard way to extend a discrete formula to a continuous parameter.

## Worked example

From \(\Gamma(1/2)=\sqrt\pi=1.772454\) and the recurrence,
\[
\Gamma\left(\frac52\right)=\frac32\Gamma\left(\frac32\right)
=\frac32\cdot\frac12\Gamma\left(\frac12\right)=\frac34\sqrt\pi=1.329340.
\]
The integral definition agrees: \(\Gamma(5/2)=\int_0^\infty t^{3/2}e^{-t}\,dt\), and numerical quadrature gives \(1.329340\) to six places. At the integers the recurrence starts from \(\Gamma(1)=1\) and gives \(\Gamma(n+1)=n!\), so \(\Gamma(5)=24\) and \(\Gamma(6)=120\). The function has poles at \(0,-1,-2,\dots\), where the recurrence divides by zero when run backwards.

## Derivation

For \(x>0\), define
\[
\Gamma(x)=\int_0^\infty t^{x-1}e^{-t}\,dt.
\]
Integrate by parts with \(u=t^{x-1}\) and \(dv=e^{-t}dt\):
\[
\Gamma(x+1)=\int_0^\infty t^xe^{-t}\,dt
=\left[-t^xe^{-t}\right]_0^\infty+x\int_0^\infty t^{x-1}e^{-t}\,dt=x\Gamma(x).
\]
The boundary term vanishes at both ends for \(x>0\). Since \(\Gamma(1)=\int_0^\infty e^{-t}dt=1\), induction gives \(\Gamma(n+1)=n!\). For \(x=1/2\), substitute \(t=u^2\):
\[
\Gamma\left(\frac12\right)=\int_0^\infty t^{-1/2}e^{-t}\,dt
=2\int_0^\infty e^{-u^2}\,du=\sqrt\pi,
\]
using the Gaussian integral. The recurrence then fixes every half-integer. Solving \(\Gamma(x)=\Gamma(x+1)/x\) for negative non-integer \(x\) extends the function leftward, and the poles appear where the iteration reaches zero. The reflection formula \(\Gamma(x)\Gamma(1-x)=\pi/\sin(\pi x)\) and the duplication formula follow from the same integral by a change of variable and a beta integral.
