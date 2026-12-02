# Maclaurin series

## Taylor series centred at zero



A Maclaurin series is a Taylor series with centre zero.

Write the coefficients as derivatives at zero divided by factorials.

The radius of convergence is inherited from the Taylor expansion.

A Maclaurin series is useful because every coefficient is read from the behaviour of the function at a single point. When the derivatives at zero are simple, the expansion can be written down directly.

## Standard Maclaurin series



The exponential function expands with reciprocal factorial coefficients.

Sine and cosine alternate signs and use odd or even powers.

The geometric series is the simplest Maclaurin series.

These standard expansions are worth memorising because they are the building blocks for more complicated functions. Substitution and algebraic manipulation extend them without recomputing derivatives.

## Building new series



Substitute a multiple of x into a known series.

Integrate or differentiate a series term by term inside its radius.

Check the interval of convergence after the operation.

After changing a series, state the new radius and check the endpoints separately. A series that is valid inside an interval may fail at one or both ends.

## Worked example

The Maclaurin series of \(e^x\) is \(\sum x^n/n!\), with radius infinity. At \(x=0.5\) the first six terms give
\[
1+0.5+0.125+0.020833+0.002604+0.000260=1.648698,
\]
against \(e^{0.5}=1.648721\), an error of \(2.3\times10^{-5}\). The series of \(\sin x\) is \(x-x^3/6+x^5/120-\cdots\), also with infinite radius, and at \(x=0.5\) the first two terms give \(0.479167\) against \(\sin0.5=0.479426\). The geometric series \(1/(1-x)=\sum x^n\) has radius one, its singularity at \(x=1\) setting the limit. The radius is a property of the function, not of the number of terms displayed.

## Derivation

If \(f\) has derivatives of every order at zero, its Maclaurin series is
\[
\sum_{n\ge0}\frac{f^{(n)}(0)}{n!}x^n.
\]
The coefficients are forced by uniqueness: any power series representing \(f\) near zero must have \(a_n=f^{(n)}(0)/n!\). Taylor's theorem with the Lagrange remainder gives
\[
f(x)=\sum_{k=0}^{n}\frac{f^{(k)}(0)}{k!}x^k+\frac{f^{(n+1)}(\xi)}{(n+1)!}x^{n+1}
\]
for some \(\xi\) between zero and \(x\). The series represents the function at \(x\) exactly when the remainder tends to zero. The radius follows from the root test,
\[
R=\frac{1}{\limsup_{n\to\infty}\left|f^{(n)}(0)/n!\right|^{1/n}},
\]
or from the distance to the nearest singularity of the function in the complex plane. For \(e^x\) and \(\sin x\) the derivatives are bounded on every interval and the factorial in the denominator wins, so the remainder tends to zero everywhere and the radius is infinite. For \(1/(1-x)\) the coefficients are all one, the root test gives radius one and the singularity at \(x=1\) explains it.
