# Integrals yielding inverse trigonometric functions

## The arctangent form



An integrand of the form one over a squared plus x squared produces an arctangent.

The coefficient is one over a.

Complete the square when the denominator is quadratic.

The pattern is easy to recognise once the denominator is a sum of squares. The constant a controls both the scale of the answer and the coefficient in front of the arctangent.

## Completing the square



Rewrite the quadratic as a shift squared plus a constant.

Substitute to reach the standard arctangent form.

Return to the original variable in the final answer.

Completing the square turns any quadratic denominator into the standard form. The shift becomes the inner variable of the arctangent and the remaining constant becomes a.

## Choosing the substitution



Match the integrand to the arcsine or arctangent pattern.

A square root of a squared minus x squared points to arcsine.

Check the sign and the constant before integrating.

Compare the integrand with the derivative formulas for arcsine and arctangent before choosing a method. A square root usually points to arcsine, while a quadratic denominator without a root points to arctangent.

## Worked example

Evaluate $\int \frac{dx}{x^2+4x+13}$.

Complete the square: $x^2+4x+13=(x+2)^2+9$. Put $u=x+2$ and $a=3$:

$$\int\frac{du}{u^2+9}=\frac13\arctan\frac{u}{3}+C=\frac13\arctan\frac{x+2}{3}+C.$$

Differentiating the answer returns $\frac13\cdot\frac{1}{1+((x+2)/3)^2}\cdot\frac13=\frac{1}{(x+2)^2+9}$, which is the integrand.

## Derivation

For the arctangent pattern, substitute $u=a\tan\theta$ with $-\pi/2<\theta<\pi/2$. Then $du=a\sec^2\theta\,d\theta$ and

$$u^2+a^2=a^2(\tan^2\theta+1)=a^2\sec^2\theta,$$

so

$$\int\frac{du}{u^2+a^2}=\int\frac{a\sec^2\theta}{a^2\sec^2\theta}\,d\theta=\frac{\theta}{a}+C=\frac1a\arctan\frac{u}{a}+C.$$

For the arcsine pattern, substitute $u=a\sin\theta$. Then $du=a\cos\theta\,d\theta$ and $\sqrt{a^2-u^2}=a\cos\theta$, so the integrand becomes $d\theta$ and the integral is $\arcsin(u/a)+C$. Completing the square reduces every quadratic denominator or quadratic under a root to one of these two forms, which is why the two patterns cover the elementary cases.
