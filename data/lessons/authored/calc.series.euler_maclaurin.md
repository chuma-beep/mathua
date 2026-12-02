# The Euler-Maclaurin formula

The Euler-Maclaurin formula relates a sum to an integral plus correction terms. It is the basis of many numerical integration rules.

## The formula

The sum from one to n of f of k equals the integral from one to n plus half the endpoint terms plus Bernoulli corrections. The first correction is the difference of endpoint derivatives. Later terms involve higher derivatives.

## Correction term

For a linear function, the integral and the sum differ by a simple endpoint term. The correction is not zero in general. The formula becomes exact when the higher derivatives vanish.

## Sum versus integral

The integral is the leading approximation. The correction accounts for the discrete sampling. The error term is controlled by the next derivative.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Worked example

Sum \(f(k)=1/k\) from \(k=1\) to \(10\). The formula gives
\[
\sum_{k=1}^{10}\frac1k=\ln 10+\frac12\left(1+\frac1{10}\right)+\frac1{12}\left(-\frac1{100}+1\right)-\frac1{720}\left(-\frac6{10^4}+6\right)+\cdots
\]
The terms are \(2.302585+0.55+0.0825-0.008332=2.926753\). Adding the next Bernoulli term, \(1/30240\) times the fifth-derivative difference, gives \(2.930721\). The true value is \(2.928968\), so the first four terms are already within \(0.0022\), and the alternating Bernoulli corrections bracket the answer. For a polynomial the series terminates and the formula becomes an identity.

## Derivation

Let \(B_1(x)=x-1/2\) and let \(B_r(x)\) be the Bernoulli polynomials, with \(B_r(0)=B_r\) the Bernoulli numbers. On each interval \([k,k+1]\),
\[
\int_k^{k+1}f(x)\,dx=\int_k^{k+1}f(x)B_1'(x)\,dx
=\frac{f(k)+f(k+1)}{2}-\int_k^{k+1}f'(x)B_1(x)\,dx.
\]
Summing over \(k=1,\dots,n-1\) telescopes the endpoint terms to \((f(1)+f(n))/2\) plus the interior values \(f(2)+\cdots+f(n-1)\). Repeating the integration by parts with \(B_1(x)=B_2'(x)/2\) and then with the higher Bernoulli polynomials produces
\[
\sum_{k=1}^{n}f(k)=\int_1^{n}f(x)\,dx+\frac{f(1)+f(n)}{2}
+\sum_{r=1}^{p}\frac{B_{2r}}{(2r)!}\left(f^{(2r-1)}(n)-f^{(2r-1)}(1)\right)+R_p.
\]
The odd Bernoulli numbers above one vanish, which is why only even indices appear. Each integration by parts trades one derivative for one Bernoulli factor, and the remainder \(R_p\) is an integral of \(f^{(2p)}\) against a bounded periodic Bernoulli polynomial. When \(f\) is a polynomial of degree \(d\), the derivative of order above \(d\) vanishes and the sum is exact after finitely many terms.
