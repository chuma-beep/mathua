# Accumulation functions

An accumulation function adds up a rate from a fixed starting point. The Fundamental Theorem connects it to an antiderivative.

## The definition

\(F(x)=\int_a^x f(t)dt\) is the accumulated change from \(a\) to \(x\). The variable \(t\) is a dummy variable.

Changing the starting point changes \(F\) by a constant, so the derivative is unchanged.

The accumulation is signed: area below the axis counts as negative change.

## The derivative

By the Fundamental Theorem of Calculus, \(F'(x)=f(x)\). The rate of accumulation is the integrand.

For \(F(x)=\int_a^x 2t\,dt\), \(F'(x)=2x\).

The derivative does not depend on the lower limit, which is why the starting point only shifts the function.

## Solving for an endpoint

To find \(x\) with \(F(x)=V\), first compute the antiderivative, then solve the resulting equation.

Check that the solution lies in the domain of the integrand and beyond the starting point.

A second solution may lie on the other side of the starting point, where the accumulated change is negative.

## Theorem (The accumulation function)

Let \(f\) be continuous on an interval containing \(a\) and define \(A(x)=\int_a^x f(t)\,dt\). Then \(A\) is differentiable and \(A'(x)=f(x)\).

## Proof

For \(h \neq 0\),
\[
\frac{A(x+h)-A(x)}{h} = \frac{1}{h}\int_x^{x+h} f(t)\,dt.
\]
By the mean value theorem for integrals this equals \(f(c_h)\) for some \(c_h\) between \(x\) and \(x+h\). As \(h \to 0\), \(c_h \to x\), and continuity of \(f\) gives \(f(c_h) \to f(x)\).

## Worked example

Let \(f(t)=t^2\) and \(a=0\). Then
\[
A(x)=\int_0^x t^2\,dt = \frac{x^3}{3}, \qquad A'(x)=x^2.
\]
At \(x=2\) the accumulation grows at rate \(4\) per unit of \(x\).

**Answer.** \(A(x)=x^3/3\) and \(A'(2)=4\).

**Check.** Differentiating \(x^3/3\) returns \(x^2\), and \(A(2)=8/3\).

### Common mistake

The lower limit \(a\) shifts \(A\) by a constant and does not change \(A'\). A common error is to differentiate the upper limit only and forget that the integrand is evaluated there: the derivative is \(f(x)\), not \(f'(x)\).
