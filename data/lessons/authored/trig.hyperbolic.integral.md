# Integrals of hyperbolic functions

The hyperbolic functions have elementary antiderivatives that follow directly from their derivatives.

## The basic antiderivatives

Reading the derivative table backwards gives \(\int\sinh x\,dx = \cosh x + C\),
\(\int\cosh x\,dx = \sinh x + C\) and \(\int \operatorname{sech}^{2}x\,dx = \tanh x + C\). At
\(x = 1\) the antiderivative \(\sinh x\) equals 1.1752, while its derivative there,
\(\cosh 1 = 1.5431\), is the integrand. No sign appears in these integrals, because the derivative
of \(\cosh\) is plus \(\sinh\). A table of derivatives read from right to left is all the table of
integrals that is needed.

## Definite integrals

Over the interval from 0 to 1, the integral of \(\cosh x\) is \(\sinh 1 \approx 1.1752\), while
the integral of \(\sinh x\) is \(\cosh 1 - \cosh 0 \approx 1.5431 - 1 = 0.5431\). The second is
the smaller because the hyperbolic sine starts at 0 and the hyperbolic cosine starts at 1. Both
answers are positive, as the graphs demand.

## The chain rule case

A scaled argument brings a reciprocal factor. For \(\cosh 3x\) the antiderivative is
\(\frac{1}{3}\sinh 3x\), so the integral from 0 to 1 is \(\frac{1}{3}\sinh 3 \approx 3.339\). For
\(\sinh 2x\) it is \(\frac{1}{2}\cosh 2x\), so the integral from 0 to 1 is
\(\frac{1}{2}(\cosh 2 - 1) \approx 1.381\).

Sketch the integrand to check the signs, then differentiate the answer to check the factor in
front of it.

## Theorem (Integrals of the hyperbolic functions)

$\int\sinh x\,dx = \cosh x + C$, $\int\cosh x\,dx = \sinh x + C$, and $\int\operatorname{sech}^2 x\,dx = \tanh x + C$. Consequently $\int_0^a\cosh x\,dx = \sinh a$.

## Proof

Each is the reverse of a derivative identity. The definite form follows by evaluating the antiderivative at the limits, using $\sinh 0 = 0$. No constant factors appear because the hyperbolic derivatives are self-consistent without the sign changes of the circular case.

## Worked example

Compute $\int_0^2\sinh x\,dx$.

**Step 1.** The antiderivative is $\cosh x$.

**Step 2.** Evaluate: $\cosh 2 - \cosh 0 = 3.7622 - 1 = 2.7622$.

**Step 3.** The integrand is positive on $(0,2)$, so the result is positive.

**Answer.** The integral is $\cosh 2 - 1 \approx 2.762$.

**Check.** $\cosh 2 = (e^2 + e^{-2})/2 \approx 3.7622$, and subtracting $1$ gives $2.7622$, consistent with the numerical area under the curve.

### Counterexample

The circular integral of cosine is sine, but the hyperbolic integral of cosine is sinh with no sign flip, and inserting one corrupts the answer. For the circular case $\int_0^{\pi/2}\cos x\,dx = 1$; the hyperbolic analogue over the same interval is $\sinh(\pi/2) \approx 2.301$, not a value involving a minus. The sign difference is structural, not arithmetic.
