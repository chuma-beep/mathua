## Introduction

> The geometric construction of the tangent from the unit circle is developed in tangent and cotangent. Here, the tangent is treated as a real function of a real variable.

The tangent function $f(x) = \tan(x)$ assigns to each angle $x,$ measured in radians, its corresponding tangent value. Its graph is a periodic curve with period $\pi$ and has vertical asymptotes where the cosine of $x$ vanishes, at $x = \pi/2 + k\pi$ with $k \in \mathbb{Z}.$ The domain is the set of all real numbers except these points, and the range is all of $\mathbb{R}.$

![IMG. 1](/diagrams/algebrica/tangent-and-cotangent-4.svg)


The tangent is the ratio of sine and cosine so it varies slowly where both change smoothly and grows or decreases without bound as the cosine approaches zero:

$$\tan(x) = \frac{\sin(x)}{\cos(x)}$$

 Near the origin the curve is almost a straight line, with $\tan(x)$ close to $x$ for small $x,$ and it steepens as $x$ approaches the first discontinuity.

## Properties

The following properties of the tangent function follow from its definition as the ratio of sine to cosine.

+ Domain: $\{\ x \in \mathbb{R} \mid x \neq \frac{\pi}{2} + k\pi \ \text{ for all } k \in \mathbb{Z} \ \}$
+ Range: $y \in \mathbb{R}$
+ Periodicity: periodic in $x$ with period $\pi$
+ Parity: odd, with $\tan(-x) = -\tan(x)$
+ Monotonicity: increasing on each interval $\left(-\frac{\pi}{2} + k\pi, \frac{\pi}{2} + k\pi\right)$ with $k \in \mathbb{Z}$
+ Roots: $x = n\pi$ with $n \in \mathbb{Z}$
+ The only integer value among the roots is $x = 0,$ since $n\pi$ is irrational for every $n \neq 0.$

## Limits, derivatives, and integrals of the tangent function

A remarkable limit describes the tangent in a neighbourhood of the origin:

$$\lim_{x \to 0} \frac{\tan(x)}{x} = 1$$

The behaviour near the first vertical asymptote is described by one-sided limits. As $x$ approaches $\pi/2$ from the left the cosine is positive and tends to zero, so the function grows without bound,

$$\lim_{x \to \frac{\pi}{2}^-} \tan(x) = +\infty$$

while from the right the cosine is negative and the values diverge to negative infinity,

$$\lim_{x \to \frac{\pi}{2}^+} \tan(x) = -\infty$$

The function is continuous and differentiable on its domain. Its derivative is:

$$\frac{d}{dx}\tan(x) = \sec^2(x)$$

The indefinite integral is:

$$\int \tan(x) \ dx = -\ln|\cos(x)| + c$$

> A broader treatment of trigonometric integrals, with the transformation and substitution techniques for the more complex cases, is given in trigonometric function integrals.

The tangent function can also be written using imaginary numbers. With $e^{ix}$ the exponential function of base $e$ and $i$ the imaginary unit, Euler's formula gives:

$$\tan(x) = \frac{e^{ix} - e^{-ix}}{i\left(e^{ix} + e^{-ix}\right)}$$

## Inverse function

On its whole domain the tangent is not injective, because the period $\pi$ makes it repeat every value in each branch. Restricted to the open interval $\left(-\frac{\pi}{2}, \frac{\pi}{2}\right),$ where it is continuous and strictly increasing, the tangent is a bijection onto $\mathbb{R}$ and admits an inverse function, the arctangent function:

$$\arctan : \mathbb{R} \to \left(-\frac{\pi}{2}, \frac{\pi}{2}\right)$$

On this restricted domain $\arctan(\tan(x)) = x,$ and $\tan(\arctan(y)) = y$ for every real $y.$

## Theorem (Properties of the tangent function)

$\tan$ has period $\pi$, is odd, strictly increasing on each interval $(-\pi/2 + k\pi, \pi/2 + k\pi)$, takes every real value once on each such interval, and its derivative is $\sec^2 x \ge 1$.

## Proof

The period and oddness follow from those of sine and cosine. The derivative is $\frac{\cos^2 x + \sin^2 x}{\cos^2 x} = \sec^2 x > 0$, so the function is strictly increasing wherever it is defined. As $x \to \pm\pi/2$ the values tend to $\pm\infty$, so by the intermediate value theorem every real value is attained, and monotonicity makes it unique on the branch.

## Worked example

Solve $\tan x = -2$ for $x \in (-\pi/2,\pi/2)$.

**Step 1.** $x = \arctan(-2)$.

**Step 2.** Numerically $x \approx -1.1071$ radians.

**Step 3.** That is about $-63.43^\circ$.

**Answer.** $x \approx -1.1071$ radians.

**Check.** $\tan(-1.1071) = -2$, and the value lies in the branch, consistent with the range of $\arctan$.

### Counterexample

Tangent is not defined at odd multiples of $\pi/2$, so "solving" there is meaningless. A computation evaluating $\tan(\pi/2)$ from $\sin/\cos$ divides by zero; the graph has a vertical asymptote, and the two one-sided limits diverge with opposite signs. Treating the asymptote as a large finite value distorts any continuity argument.
