# Differentiation under the integral sign

The Leibniz rule differentiates an integral with respect to a parameter. It moves the derivative inside the integral and adds boundary terms when the limits depend on the parameter.

## Differentiating under the integral

For a parameter a inside the integrand, differentiate the integrand with respect to a. Integrate that derivative over the same interval. The result is the derivative of the original integral when the integrand is sufficiently smooth.

## Evaluating at a parameter

After differentiating, substitute the chosen parameter value. The resulting integral is usually simpler than the original. This is the standard way to evaluate an integral that depends on a parameter.

## Integrating after differentiating

Sometimes it is easier to integrate the derivative first and then differentiate. The two operations commute under the same regularity conditions. Check the boundary terms when the limits depend on the parameter.

Practice connects the three sections: state the relation, carry out the computation and interpret the result. A second method is a useful check when one is available.

## Theorem (Differentiating an integral with variable limits)

If \(F(x)=\int_{a(x)}^{b(x)} f(x,t)\,dt\) with \(a,b\) differentiable and \(f, f_x\) continuous, then
\[
F'(x)=f(x,b(x))\,b'(x)-f(x,a(x))\,a'(x)+\int_{a(x)}^{b(x)} f_x(x,t)\,dt.
\]
When the integrand does not depend on \(x\), the last term vanishes.

## Proof

Write \(F(x)=G(x,a(x),b(x))\) where \(G(x,u,v)=\int_u^v f(x,t)\,dt\). The fundamental theorem gives \(G_v=f(x,v)\) and \(G_u=-f(x,u)\), while differentiating under the integral gives \(G_x=\int_u^v f_x\,dt\). The chain rule along \(x\mapsto (x,a(x),b(x))\) produces the three terms.

## Worked example

Differentiate \(F(x)=\int_0^{x^2}\sin t\,dt\). Here the integrand does not depend on \(x\), and the lower limit is constant. Hence
\[
F'(x)=\sin(x^2)\cdot 2x.
\]
At \(x=1\) the rate is \(2\sin 1 \approx 1.683\).

**Answer.** \(F'(x)=2x\sin(x^2)\).

**Check.** The direct computation \(F(x)=1-\cos(x^2)\) gives \(F'(x)=2x\sin(x^2)\).

### Common mistake

Only the upper limit contributes when the integrand is independent of \(x\), but its derivative \(b'(x)\) must still multiply the integrand. A common error is to answer \(\sin(x^2)\) and drop the factor \(2x\), or to differentiate a variable lower limit with the wrong sign.
