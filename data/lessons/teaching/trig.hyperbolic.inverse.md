# Inverse Hyperbolic Functions

**Inverse hyperbolic function:** the inverse of a hyperbolic function, defined by a logarithm because the hyperbolic functions are built from exponentials.

## Why a logarithm appears

The hyperbolic functions are combinations of exponentials, so solving for the input of a hyperbolic function means solving an equation in an exponential, and the answer is a logarithm. The inverse hyperbolic sine of a value is the logarithm of that value plus the square root of the value squared plus one, and the inverse hyperbolic cosine is the logarithm of the value plus the square root of the value squared minus one. The inverse hyperbolic tangent is half the logarithm of one plus the value over one minus the value.

## Domains and ranges

The inverse hyperbolic sine is defined on the whole line, because the hyperbolic sine takes every real value. The inverse hyperbolic cosine is defined only from one upward, because the hyperbolic cosine has a minimum of one there, and its range is the nonnegative half line. The inverse hyperbolic tangent is defined strictly between minus one and one, because the hyperbolic tangent takes values in that open interval. Each domain is the range of the corresponding hyperbolic function.

## Worked reading

Given a hyperbolic sine equal to a fraction from a right triangle, the hyperbolic cosine follows from the basic identity: it is the square root of one plus the square of the fraction, which for a Pythagorean triple is another exact fraction. A hyperbolic sine of three fifths gives a hyperbolic cosine of four fifths, and the inverse hyperbolic sine is then the logarithm of the sum. The computation stays exact because the identity replaces the exponential with a triangle relation.

## Theorem (Inverse hyperbolic functions)

$\operatorname{arsinh} x = \ln(x + \sqrt{x^2+1})$ for all real $x$, and $\operatorname{artanh} x = \frac12\ln\frac{1+x}{1-x}$ for $|x| < 1$. Their derivatives are $1/\sqrt{x^2+1}$ and $1/(1-x^2)$ respectively.

## Proof

Set $y = \operatorname{arsinh} x$, so $x = \sinh y = (e^y - e^{-y})/2$. Multiplying by $e^y$ gives a quadratic in $e^y$, whose positive root is $e^y = x + \sqrt{x^2+1}$, and taking logarithms gives the formula. The artanh form follows similarly from solving a quadratic for $e^{2y}$, and the derivatives are the reciprocals of the derivatives of the hyperbolic functions.

## Worked example

Compute $\operatorname{arsinh} 1$ exactly.

**Step 1.** The formula gives $\ln(1 + \sqrt2)$.

**Step 2.** Numerically $\ln 2.4142 \approx 0.8814$.

**Step 3.** Check: $\sinh 0.8814 \approx 1.0000$.

**Answer.** $\operatorname{arsinh} 1 = \ln(1+\sqrt2) \approx 0.8814$.

**Check.** Differentiating the formula gives $1/\sqrt{2} \approx 0.7071$ at $x = 1$, matching $1/\sqrt{x^2+1}$.

### Counterexample

The logarithmic form of arsinh has no real issue, but artanh diverges at $|x| = 1$, and using it beyond that range takes the logarithm of a negative number. At $x = 2$ the expression $\frac12\ln(-3)$ is undefined over the reals, matching the fact that $\tanh$ never equals $2$. The domain $(-1,1)$ is forced by the range of the hyperbolic tangent.
