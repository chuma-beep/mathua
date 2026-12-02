# Integrals involving logarithms

## The logarithm as an antiderivative



The integral of one over x is the natural logarithm of the absolute value.

A linear inner function contributes a reciprocal factor.

The absolute value keeps the answer valid on both sides of zero.

The natural logarithm appears whenever the integrand contains a reciprocal linear factor. The absolute value is essential because the logarithm is defined on both sides of the singularity.

## Integration by parts with logarithms



Take the logarithm as the differentiated factor.

The remaining factor is often a power.

The new integral is usually polynomial.

Choosing the logarithm as the part to differentiate removes it from the remaining integral. The polynomial factor is then easy to integrate.

## Logarithmic substitution



A logarithm in the integrand suggests substituting for the logarithm.

The derivative of the logarithm supplies the remaining factor.

Convert the answer back to the original variable.

Substituting for the logarithm converts a product into a single power. The same idea handles powers of the logarithm and logarithms inside roots.

## Worked example

Evaluate $\int_1^e x\ln x\,dx$.

Integrate by parts with $u=\ln x$ and $dv=x\,dx$. Then $du=dx/x$ and $v=x^2/2$, so

$$\int x\ln x\,dx=\frac{x^2}{2}\ln x-\int\frac{x}{2}\,dx=\frac{x^2}{2}\ln x-\frac{x^2}{4}+C.$$

On $[1,e]$,

$$\left[\frac{x^2}{2}\ln x-\frac{x^2}{4}\right]_1^e=\frac{e^2}{2}-\frac{e^2}{4}+\frac14=\frac{e^2+1}{4}\approx 2.0973.$$

The result is positive, as it must be, because the integrand is positive on the whole interval.

## Derivation

The product rule gives $d(uv)=u\,dv+v\,du$, and integrating over $[a,b]$ yields

$$\int_a^b u\,dv=[uv]_a^b-\int_a^b v\,du.$$

Choosing $u=\ln x$ makes $du=dx/x$, which removes the logarithm from the remaining integral, and choosing $dv=x\,dx$ gives $v=x^2/2$. The same choice works for $\int x^n\ln x\,dx$ with $n\ne -1$, producing

$$\int x^n\ln x\,dx=\frac{x^{n+1}}{n+1}\ln x-\frac{x^{n+1}}{(n+1)^2}+C.$$

For $n=-1$ the power rule fails and the integral is $\frac12(\ln x)^2$, which follows from the substitution $u=\ln x$.
