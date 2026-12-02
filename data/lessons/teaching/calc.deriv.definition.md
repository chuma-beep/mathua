# The derivative as a limit

This lesson develops the derivative as a limit through three connected ideas. Work through the sections in order and check each example before moving on.

## The limit of a difference quotient

The derivative at a point is the limit of the difference quotient as the step size shrinks. The quotient is the slope of a secant line, and the limit is the slope of the tangent line.

Write the definition with the point fixed and the step size as the variable. The numerator is a change in output and the denominator is a change in input. The limit must exist and be finite.

The definition is not only a formula to memorise. It explains why differentiability is a local property and why a sharp corner has no derivative.

## Evaluating the limit algebraically

For a polynomial, expand the numerator and cancel the step size. The cancelled factor is the source of the zero in the denominator before the limit is taken.

After cancellation, substitute zero for the step size. The remaining expression is the derivative. Checking the result against a derivative rule is a useful verification.

For a rational function, combine fractions before cancelling. For a radical, multiply by the conjugate. The algebra is different but the limiting step is the same.

## Interpreting the derivative

The derivative measures the instantaneous rate of change of the output with respect to the input. Its units are output units per input unit.

At a point where the derivative is positive the function is increasing. Where it is negative the function is decreasing. Where it is zero the tangent is horizontal and the point is a candidate extremum.

The definition also gives a linear approximation. Near the point, the function is close to its tangent line, with an error that shrinks faster than the step size.

## Theorem (the derivative at a point)

The derivative of \(f\) at \(a\) is
\[
f'(a)=\lim_{h\to 0}\frac{f(a+h)-f(a)}{h},
\]
when this limit exists. The number \(f'(a)\) is the slope of the tangent line
to the graph at \((a,f(a))\), and the tangent line is
\[
y=f(a)+f'(a)(x-a).
\]

## Proof

The difference quotient is the slope of the secant through
\((a,f(a))\) and \((a+h,f(a+h))\). As \(h\to0\), the second point approaches
the first along the graph, and the limit of the secant slopes is defined as the
tangent slope. The tangent line is the line through \((a,f(a))\) with that
slope, which is the displayed equation.

## Worked example

Differentiate \(f(x)=x^{2}\) at \(a=3\) from the definition.

The difference quotient is
\[
\frac{(3+h)^{2}-9}{h}=\frac{9+6h+h^{2}-9}{h}=6+h.
\]
For \(h\neq0\) this equals \(6+h\), and as \(h\to0\) it tends to \(6\). Hence
\(f'(3)=6\).

**Answer.** \(6\).

**Check.** The power rule gives \(f'(x)=2x\), so \(f'(3)=6\), in agreement. The
tangent line at \((3,9)\) is \(y=9+6(x-3)\).

### Common mistake

The derivative is a limit of slopes, not the slope of a particular
secant. Choosing \(h=0.01\) gives \(6.01\), which is close to but not equal to
\(f'(3)\). Also \(f'(3)\) is a rate, not the value \(f(3)=9\); the two numbers
answer different questions.
