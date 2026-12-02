# Improper integrals with unbounded integrands

## An unbounded integrand

An integrand can be unbounded at an endpoint and still have finite area. For \(\int_0^1 x^{-1/2} dx\) the antiderivative is \(2\sqrt{x}\), so the integral from \(a\) to 1 is \(2 - 2\sqrt{a}\), which tends to 2 as \(a\) falls to zero. The area under the spike is finite.

## The comparison test

The comparison test settles most cases. If \(f\) lies between 0 and \(g\) near the bad point and the integral of \(g\) converges, so does the integral of \(f\). On the interval from 0 to 1 the bound \(x^{-1/2}/(1+x) \le x^{-1/2}\) holds. The larger integral is 2, so the smaller one converges too.

## When the integral converges

For \(x^{-p}\) at zero the test is \(p < 1\). The cases differ sharply: \(\int_0^1 x^{-1/2} dx = 2\) converges, while \(\int_0^1 x^{-1} dx\) diverges, since the value from \(a\) to 1 is \(-\ln a\), which is 6.9078 at \(a = 0.001\). The boundary \(p = 1\) is the divergent one.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Worked example

Show that $\int_0^1\ln x\,dx$ converges and find its value.

The integrand is unbounded at zero, so the integral is defined as

$$\lim_{a\to0^+}\int_a^1\ln x\,dx.$$

An antiderivative is $x\ln x-x$, so

$$\int_a^1\ln x\,dx=(1\ln1-1)-(a\ln a-a)=-1-a\ln a+a.$$

As $a\to0^+$, $a\ln a\to0$ and $a\to0$, so the limit is $-1$. The area is finite and negative, because the logarithm is negative on $(0,1)$.

## Derivation

An improper integral at an endpoint is the limit of proper integrals over $[a,1]$ as $a\to0^+$. For $x^{-p}$,

$$\int_a^1 x^{-p}\,dx=\frac{1-a^{1-p}}{1-p}\quad(p\ne1),\qquad \int_a^1\frac{dx}{x}=-\ln a.$$

For $p<1$ the power $a^{1-p}\to0$, so the limit is $1/(1-p)$. For $p=1$ the limit is infinite. For $p>1$ the expression diverges. The comparison test follows from monotonicity: if $0\le f\le g$ on $(0,1]$, then $\int_a^1 f\le\int_a^1 g$, and a bounded increasing function of $a$ has a finite limit. Hence a dominating convergent integral forces the smaller one to converge, while a diverging minorant forces divergence.
