# Holder's inequality for integrals

## The inequality

Holder's inequality bounds an integral of a product by two separate integrals: \(\int |fg| \le (\int |f|^p)^{1/p}(\int |g|^q)^{1/q}\). Equality holds when \(|f|^p\) is proportional to \(|g|^q\), which is the case of proportional powers throughout the interval. The discrete and integral forms are proved the same way, from Young's inequality for a product of two numbers.

## Conjugate exponents

The exponents are conjugate, meaning \(1/p + 1/q = 1\). The pairs \(p = 2, q = 2\) and \(p = 3, q = 3/2\) both qualify, since \(1/3 + 2/3 = 1\). Cauchy-Schwarz is the case \(p = q = 2\), the most used member of the family.

## A worked pair

A worked pair: \(f(x) = x\) and \(g(x) = 1\) on the interval from 0 to 1 with \(p = q = 2\). The left side is \(\int_0^1 x\,dx = 1/2\). The right side is \(\sqrt{1/3}\) times \(\sqrt{1}\), about 0.5774. The bound holds. The gap is real rather than a rounding effect.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Derivation

Start from Young's inequality. For $p,q>1$ with $1/p+1/q=1$ and $A,B\ge0$,

$$AB\le\frac{A^p}{p}+\frac{B^q}{q},$$

which follows by integrating the concave logarithm or by minimising $A^p/p+B^q/q$ subject to $AB=1$. Apply it pointwise with

$$A=\frac{|f(x)|}{\|f\|_p},\qquad B=\frac{|g(x)|}{\|g\|_q}.$$

Then

$$\frac{|f(x)g(x)|}{\|f\|_p\|g\|_q}\le\frac{|f(x)|^p}{p\|f\|_p^p}+\frac{|g(x)|^q}{q\|g\|_q^q}.$$

Integrating over the interval gives

$$\frac{\|fg\|_1}{\|f\|_p\|g\|_q}\le\frac1p+\frac1q=1,$$

which is Hölder's inequality. The case $p=q=2$ is Cauchy-Schwarz, obtained from $2AB\le A^2+B^2$. Equality in Young's inequality requires $A^p=B^q$, so equality in Hölder requires $|f|^p$ and $|g|^q$ proportional almost everywhere.
