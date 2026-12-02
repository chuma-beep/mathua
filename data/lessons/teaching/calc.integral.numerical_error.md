# Error Bounds for Numerical Integration

**Error bound:** the guaranteed maximum error of the trapezoid and Simpson rules, read from a derivative of the integrand and the step size.

## Where the bound comes from

The trapezoid rule replaces the curve on each subinterval by a chord. Repeating this on every subinterval and summing the local errors is what leaves the global error, and the local error on one subinterval is governed by the second derivative of the integrand. This gives a bound equal to the maximum size of the second derivative, times the cube of the interval length, divided by twelve times the square of the number of subintervals. The bound is therefore smaller when the curve is straighter and when the subintervals are finer.

## Doubling the subintervals

Because the trapezoid error falls like the square of the number of subintervals, halving the step reduces it by about a factor of four. This is the practical rule for choosing how many subintervals to use: compute the bound, compare it with the tolerance, and increase the number of subintervals until the bound is below the tolerance. The fourth power of the step governs Simpson's rule, so it converges faster, at the cost of needing an extra function value per subinterval.

## Reading the estimate honestly

The bound uses the largest size of the second derivative on the interval, which is often not known exactly and must itself be bounded. A bound that is larger than necessary is still correct, just pessimistic, and refinements compare successive estimates instead of bounding the derivative. The same structure recurs for other quadrature rules, each with its own derivative order and power of the step, so understanding one bound gives the pattern for the rest.

## Worked example

Bound the trapezoid error for $\int_0^1 e^x\,dx$ with four subintervals and compare it with the actual error.

Here $h=1/4$ and $f''(x)=e^x$, so $\max|f''|=e$ on $[0,1]$. The bound is

$$|E_T|\le\frac{(b-a)h^2}{12}\max|f''|=\frac{1\cdot(1/16)}{12}\,e=\frac{e}{192}\approx 0.014158.$$

The trapezoid estimate is

$$T_4=\frac{1}{8}\left(1+2e^{1/4}+2e^{1/2}+2e^{3/4}+e\right)=1.727222.$$

The exact value is $e-1=1.718282$, so the actual error is $0.008940$, inside the bound and about $63$ percent of it.

## Derivation

On one subinterval of length $h$, the trapezoid rule integrates the chord through the endpoints. The error is the integral of $f$ minus the integral of the chord, and two integrations by parts give

$$\int_{x_0}^{x_0+h} f(x)\,dx-\frac{h}{2}\big(f(x_0)+f(x_0+h)\big)=-\frac{h^3}{12}f''(\xi)$$

for some $\xi$ in the subinterval. Summing over the $n$ subintervals with $h=(b-a)/n$,

$$E_T=-\frac{h^2}{12}\sum_{i=1}^n h\,f''(\xi_i)=-\frac{(b-a)h^2}{12}f''(\bar\xi)$$

for some $\bar\xi$ in $[a,b]$, by the mean value property of continuous $f''$. The same argument with the cubic interpolant gives $E_S=-(b-a)h^4f''''(\bar\xi)/180$ for Simpson's rule, which is why its error carries the fourth power of the step.
