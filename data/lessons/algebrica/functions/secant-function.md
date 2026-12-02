## Introduction

> The geometric construction of the secant from the unit circle is developed in secant and cosecant. Here, the secant is treated as a real function of a real variable.

The secant function $f(x) = \sec(x)$ assigns to each angle $x,$ measured in radians, the reciprocal of its cosine value, defined wherever $\cos(x) \neq 0.$ Its graph is a periodic curve with period $2\pi$ and has vertical asymptotes where the cosine of $x$ vanishes, at $x = \pi/2 + k\pi$ with $k \in \mathbb{Z}.$ The domain is the set of all real numbers except these points, and the range is $(-\infty, -1] \cup [1, +\infty).$

![IMG. 1](/diagrams/algebrica/secant-and-cosecant-3.svg)


The secant is the reciprocal of the cosine, so it stays bounded where the cosine is near $\pm 1$ and grows without bound as the cosine approaches zero:

$$\sec(x) = \frac{1}{\cos(x)}$$

Because the cosine never exceeds 1 in absolute value, its reciprocal never falls between $-1$ and 1, and each branch reaches a single extremum of 1 or $-1$ where the cosine equals $\pm 1$ before diverging toward the neighbouring asymptotes.

## Properties

The following properties of the secant function follow from its definition as the reciprocal of the cosine.

+ Domain: $\{\ x \in \mathbb{R} \mid x \neq \frac{\pi}{2} + k\pi \ \text{ for all } k \in \mathbb{Z} \ \}$
+ Range: $y \in (-\infty, -1] \cup [1, +\infty)$
+ Periodicity: periodic in $x$ with period $2\pi$
+ Parity: even, with $\sec(-x) = \sec(x)$
+ The graph has vertical asymptotes at $x = \frac{\pi}{2} + k\pi$ with $k \in \mathbb{Z}$

## Relation with the tangent

The secant and the tangent are tied by a Pythagorean identity. Dividing $\sin^2(x) + \cos^2(x) = 1$ by $\cos^2(x)$ and using the reciprocal definitions gives:

$$\sec^2(x) = 1 + \tan^2(x)$$

The two functions share the same vertical asymptotes, and the secant grows together with the tangent.

## Limits, derivatives, and integrals of the secant function

Near the origin the cosine reaches its maximum, so the secant takes its least positive value:

$$\lim_{x \to 0} \sec(x) = 1$$

The behaviour near the first vertical asymptote is described by one-sided limits. As $x$ approaches $\pi/2$ from the left the cosine is positive and tends to zero, so the function grows without bound,

$$\lim_{x \to \frac{\pi}{2}^-} \sec(x) = +\infty$$

while from the right the cosine is negative and the values diverge to negative infinity,

$$\lim_{x \to \frac{\pi}{2}^+} \sec(x) = -\infty$$

The function is continuous and differentiable on its domain. Its derivative is:

$$\frac{d}{dx}\sec(x) = \sec(x)\tan(x)$$

The indefinite integral is:

$$\int \sec(x) \ dx = \ln\left|\sec(x) + \tan(x)\right| + c$$

> A broader treatment of trigonometric integrals, with the transformation and substitution techniques for the more complex cases, is given in trigonometric function integrals.

The secant function can also be written using imaginary numbers. With $e^{ix}$ the exponential function of base $e$ and $i$ the imaginary unit, Euler's formula gives:

$$\sec(x) = \frac{2}{e^{ix} + e^{-ix}}$$

## Theorem (Properties of the secant function)

$\sec x = 1/\cos x$ has period $2\pi$, is even, satisfies $\sec x \ge 1$ or $\sec x \le -1$, and has vertical asymptotes at odd multiples of $\pi/2$. Its derivative is $\sec x\tan x$.

## Proof

The reciprocal of an even function is even, and the period of the cosine carries over. Since $|\cos x| \le 1$, the reciprocal has magnitude at least $1$, with equality at multiples of $\pi$. The derivative follows from the chain rule applied to $(\cos x)^{-1}$, and the asymptotes occur where the cosine vanishes.

## Worked example

Find the derivative of $\sec x$ at $x = \pi/4$.

**Step 1.** $\sec(\pi/4) = \sqrt2$ and $\tan(\pi/4) = 1$.

**Step 2.** The derivative is $\sqrt2\cdot1 = \sqrt2$.

**Step 3.** Numerically about $1.414$.

**Answer.** $(\sec)'(\pi/4) = \sqrt2$.

**Check.** The difference quotient from $\pi/4 - 0.001$ to $\pi/4 + 0.001$ gives about $1.414$, consistent with the formula.

### Counterexample

The secant has no zeros, so equations of the form $\sec x = 0$ have no solution. This is a consequence of the range $(-\infty,-1] \cup [1,\infty)$; a solver that mechanically inverts to $\cos x = 1/0$ produces an undefined expression rather than a root. The absence of zeros matters in integration, where $\sec$ never changes sign on a branch.
