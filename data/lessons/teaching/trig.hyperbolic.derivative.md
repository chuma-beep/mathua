# Derivatives of Hyperbolic Functions

**Hyperbolic derivative:** the derivative of the hyperbolic sine is the hyperbolic cosine, the derivative of the hyperbolic cosine is the hyperbolic sine, and the derivative of the hyperbolic tangent is the hyperbolic secant squared.

## The two basic derivatives

Differentiating the definitions in terms of exponentials gives the hyperbolic sine derivative as the hyperbolic cosine and the hyperbolic cosine derivative as the hyperbolic sine, with no sign change in either. This is the one place the hyperbolic functions are simpler than the trigonometric ones, where differentiating the cosine produces a minus sine. The absence of the sign change is what makes the hyperbolic functions the natural solutions of the equation in which a function equals its own second derivative.

## The quotient derivatives

The hyperbolic tangent is the hyperbolic sine over the hyperbolic cosine, so the quotient rule gives the hyperbolic secant squared, which is also one minus the hyperbolic tangent squared. The hyperbolic cotangent gives minus the hyperbolic cosecant squared, the hyperbolic secant gives minus the secant times the tangent, and the hyperbolic cosecant gives minus the cosecant times the cotangent. The signs follow the pattern of the trigonometric derivatives but with the roles of the two basic functions exchanged.

## Chain rule and uses

Composing a hyperbolic function with an inner function multiplies the derivative by the inner derivative, exactly as for any other function. The derivatives are what make the hyperbolic functions useful in integration, because an integral of a hyperbolic sine is a hyperbolic cosine with no sign to correct. They also appear in the solutions of the wave and heat equations on unbounded domains, where the exponential growth of the hyperbolic functions matches the growth of the solutions.

## Theorem (Derivatives of the hyperbolic functions)

$(\sinh x)' = \cosh x$, $(\cosh x)' = \sinh x$, $(\tanh x)' = \operatorname{sech}^2 x$, and $(\operatorname{sech} x)' = -\operatorname{sech} x\tanh x$.

## Proof

Differentiate the exponential definitions directly. The derivative of $\sinh$ is $(e^x + e^{-x})/2 = \cosh x$, and of $\cosh$ is $(e^x - e^{-x})/2 = \sinh x$. The tangent derivative follows from the quotient rule and the identity $\cosh^2 - \sinh^2 = 1$, and the secant derivative from the chain rule on $1/\cosh$.

## Worked example

Differentiate $f(x) = \sinh(x^2)$.

**Step 1.** The chain rule gives $\cosh(x^2)\cdot2x$.

**Step 2.** At $x = 1$ this is $2\cosh 1 \approx 3.086$.

**Step 3.** The sign is positive since both factors are positive.

**Answer.** $f'(x) = 2x\cosh(x^2)$, and $f'(1) \approx 3.086$.

**Check.** The function is increasing at $x = 1$, consistent with the positive derivative, and symmetry gives $f'(-1) = -3.086$, as an odd derivative of an even function requires.

### Counterexample

The circular derivatives have alternating signs, and copying that pattern for hyperbolic functions produces errors. The second derivative of $\cosh$ is $+\cosh$, not $-\cosh$; at $x = 0$ this is $1$, while the circular analogue would be $-1$. The missing sign change is exactly the difference between oscillation and exponential growth.
