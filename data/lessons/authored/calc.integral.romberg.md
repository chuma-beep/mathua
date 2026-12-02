# Romberg extrapolation

Romberg integration combines trapezoid estimates at finer and finer grids. Richardson extrapolation removes the leading error term at each stage, and the result is a triangular table of increasingly accurate values.

## Richardson extrapolation

Let \(T(h)\) be the trapezoid estimate with step \(h\). For a smooth function the error has an expansion in powers of \(h^2\). The first extrapolated value is
\[
R_{1,1}=T(h/2)+\frac{T(h/2)-T(h)}{3}.
\]
The denominator 3 comes from the ratio of the two error terms. The combination cancels the \(h^2\) error and leaves a value accurate to order \(h^4\).

The same idea applies at every level. Each new column removes one more power of \(h^2\) from the error.

## The second column

The next column uses the denominator \(4^2-1=15\):
\[
R_{k,2}=R_{k,1}+\frac{R_{k,1}-R_{k-1,1}}{15}.
\]
The two entries being combined must come from grids whose step sizes differ by a factor of two. Mixing entries from other levels breaks the cancellation.

In general, column \(j\) uses the divisor \(4^j-1\). The denominators grow quickly, so the later columns need very accurate input values.

## The full table

A Romberg table is built row by row. Each row starts with a trapezoid estimate, then fills columns from left to right. The diagonal entry is the most accurate value in that row.

The order matters. Compute \(R_{1,1}\) from the first two trapezoid values, then \(R_{2,1}\) from the next two, then \(R_{2,2}\) from those two extrapolations. A mistake in an early entry propagates through every entry to its right.

## Worked example

Apply Romberg extrapolation to $\int_0^1 e^x\,dx$.

The first trapezoid values are

$$T(1)=1.859141,\qquad T(1/2)=1.753931,\qquad T(1/4)=1.727222.$$

The first extrapolation is

$$R_{1,1}=T(1/2)+\frac{T(1/2)-T(1)}{3}=1.753931+\frac{-0.105210}{3}=1.718861.$$

The second row begins with

$$R_{2,1}=T(1/4)+\frac{T(1/4)-T(1/2)}{3}=1.727222+\frac{-0.026709}{3}=1.718319,$$

and the diagonal is

$$R_{2,2}=R_{2,1}+\frac{R_{2,1}-R_{1,1}}{15}=1.718319+\frac{-0.000542}{15}=1.718283.$$

The exact value is $1.718282$, so two extrapolations already give five correct decimal places.

## Derivation

The Euler-Maclaurin formula for the trapezoid rule is

$$T(h)=I+c_2h^2+c_4h^4+c_6h^6+\cdots$$

for a smooth integrand, with coefficients independent of $h$. Replacing $h$ by $h/2$ gives the same expansion with each power divided by $4^j$. The combination

$$\frac{4T(h/2)-T(h)}{3}=T(h/2)+\frac{T(h/2)-T(h)}{3}$$

cancels the $h^2$ term and leaves an error of order $h^4$. Repeating the argument on the extrapolated values cancels successive powers, and the recursion is

$$R_{k,j}=R_{k,j-1}+\frac{R_{k,j-1}-R_{k-1,j-1}}{4^{j-1}-1}.$$

The denominator for the second column is $4^2-1=15$, and each later column removes one more even power of $h$.
