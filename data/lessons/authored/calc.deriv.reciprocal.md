# The reciprocal rule

The reciprocal rule differentiates \(1/g\) without expanding a quotient. It is the quotient rule with a constant numerator, and it is the fastest route for negative powers.

## The formula

For \(g(x)=x^{n}\), the derivative of \(1/g\) is \(-n/x^{n+1}\). The coefficient is the negative of the exponent and the power rises by one.

## At a point

At \(x=a\) with \(g(x)=x\), the slope of \(1/g\) is \(-1/a^{2}\). Squaring the point gives the magnitude of the denominator.

## The quotient link

Writing \(1/g\) as \(1/g\) and applying the quotient rule gives \(-g'/g^{2}\). The numerator is the negative derivative of the denominator and the denominator is squared.

To check your understanding, differentiate a negative power, evaluate the denominator and apply the quotient rule.

The reciprocal rule is the quotient rule with a constant numerator.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Derivative of the reciprocal)

For \(x\neq0\),
\[
\frac{d}{dx}\frac{1}{x}=-\frac{1}{x^2}.
\]
More generally, if \(u\) is differentiable and \(u(x)\neq0\), then
\[
\frac{d}{dx}\frac{1}{u(x)}=-\frac{u'(x)}{u(x)^2}.
\]

## Proof

Use the quotient rule on \(1/x\):
\[
\left(\frac{1}{x}\right)'=\frac{0\cdot x-1\cdot1}{x^2}=-\frac{1}{x^2}.
\]
For the composite, apply the chain rule to \(v\mapsto 1/v\) with \(v=u(x)\), whose derivative at \(v\) is \(-1/v^2\). Multiplying by \(u'(x)\) gives the stated formula.

## Worked example

Differentiate \(f(x)=\frac{1}{x+2}\) at \(x=1\). Here \(u=x+2\) and \(u'=1\), so
\[
f'(x)=-\frac{1}{(x+2)^2},\qquad f'(1)=-\frac{1}{9}.
\]
A small increase of \(0.01\) in \(x\) lowers \(f\) by about \(0.00111\).

**Answer.** \(f'(x)=-1/(x+2)^2\) and \(f'(1)=-1/9\approx-0.1111\).

**Check.** Directly, \(f(1)=1/3\) and \(f(1.01)=1/3.01\approx0.33223\), a drop of \(0.00111\), matching \(-0.1111\cdot0.01\).

### Common mistake

The derivative of \(1/x\) is not \(\ln x\) and not \(-1/x\). The logarithm is an antiderivative of \(1/x\), not its derivative, and the missing square is a common slip from differentiating \(x^{-1}\) as \(-x^{0}\).
