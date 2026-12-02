# Trigonometric Identities

![Unit circle with labeled angles](/diagrams/algebrica/unit-circle-labeled.svg)

## Introduction

A trigonometric identity is an equation involving trigonometric functions that holds for every admissible value of the variables. Unlike a trigonometric equation, which is solved for a specific set of angles, an identity is an equality valid throughout the common domain of the functions it relates. The study of these identities organises the algebraic relationships that tie sine and cosine, tangent and cotangent together, and provides the tools needed to manipulate trigonometric expressions into equivalent forms that are easier to evaluate, differentiate, integrate, or interpret geometrically.

The identities presented below are grouped into families according to the type of transformation they perform. Some express a function of a modified angle in terms of the original angle, others convert products into sums or sums into products, and others still reduce a general angle to a parametric variable. Each group plays a distinct role in the resolution of trigonometric equations, in the simplification of expressions, and in the broader apparatus of calculus.

## Fundamental identities

Before examining the transformations that relate trigonometric functions of different angles, it is useful to recall the elementary identities that connect the six trigonometric functions at a single angle. These identities descend directly from the definitions on the unit circle and from the Pythagorean theorem, and they form the algebraic foundation on which every subsequent identity is built. The Pythagorean identity expresses the constraint that the coordinates of any point on the unit circle satisfy the equation of the circle itself:

\[
\sin^2(\theta) + \cos^2(\theta) = 1
\]

Dividing both sides of this identity by \(\cos^2(\theta)\), provided \(\cos(\theta) \neq 0\), yields the corresponding identity involving the tangent and the secant:

\[
1 + \tan^2(\theta) = \sec^2(\theta)
\]

An analogous division by \(\sin^2(\theta)\), under the assumption \(\sin(\theta) \neq 0\), produces the identity involving the cotangent and the cosecant:

\[
1 + \cot^2(\theta) = \csc^2(\theta)
\]

The quotient identities relate tangent and cotangent to the ratio of sine and cosine. They follow directly from the definitions of the four functions on the unit circle:

\[
\begin{align}
&\tan(\theta) = \frac{\sin(\theta)}{\cos(\theta)} \\\\[6pt]
&\cot(\theta) = \frac{\cos(\theta)}{\sin(\theta)}
\end{align}
\]

> The first identity is valid for \(\cos(\theta) \neq 0\), the second for \(\sin(\theta) \neq 0\). Together, the Pythagorean and quotient identities are sufficient to re-express any trigonometric expression in terms of sine and cosine alone, a reduction that is often the first step in the simplification of more elaborate formulas.

## Reference angles and reflections

The method of reference angles, sometimes called the method of reflections, is a family of identities that allow one to express a trigonometric function of a non-acute angle in terms of the corresponding acute angle in the first quadrant of the Cartesian plane. Any trigonometric function, whether sine, cosine, tangent, or cotangent, with an argument of the form:

\[
\frac{\pi}{2} \pm \alpha,\\, \quad \pi \pm \alpha,\\, \quad \frac{3\pi}{2} \pm \alpha,\\, \quad 2\pi - \alpha
\]

can be rewritten as a function of the acute angle \(\alpha\), with an appropriate adjustment of the sign determined by the quadrant in which the angle lies. Consider the angle:

\[
\frac{\pi}{2} + \alpha
\]

In Cartesian coordinates, this angle lies in the second quadrant. A direct geometric analysis of the corresponding point on the unit circle yields the following two identities:

\[
\begin{align}
&\sin\left(\frac{\pi}{2} + \alpha\right) = \cos\alpha \\\\[6pt]
&\cos\left(\frac{\pi}{2} + \alpha\right) = -\sin\alpha
\end{align}
\]

The vertical segment associated with the sine of \(\alpha\) in the first quadrant has the same length as the horizontal segment associated with the cosine of \(\frac{\pi}{2} + \alpha\) in the second quadrant, while the sign of the cosine becomes negative because the second quadrant lies to the left of the vertical axis. The same procedure applied to every angle of the form listed above produces a full catalogue of reduction formulas, discussed in detail in the page on reduction formulas and reference angles.


## Sum and difference

The sum and difference formulas express a trigonometric function of the sum or difference of two angles as a combination of the trigonometric functions of the individual angles. For sine and cosine the following identities hold:

\[
\begin{align}
&\sin(a + b) = \sin(a)\cos(b) + \cos(a)\sin(b) \\\\[6pt]
&\sin(a - b) = \sin(a)\cos(b) - \cos(a)\sin(b) \\\\[6pt]
&\cos(a + b) = \cos(a)\cos(b) - \sin(a)\sin(b) \\\\[6pt]
&\cos(a - b) = \cos(a)\cos(b) + \sin(a)\sin(b)
\end{align}
\]

The analogous identities for tangent and cotangent follow by taking the ratio of the corresponding sine and cosine formulas, provided the denominators do not vanish:

\[
\begin{align}
&\tan(a + b) = \frac{\tan(a) + \tan(b)}{1 - \tan(a)\tan(b)} \\\\[6pt]
&\tan(a - b) = \frac{\tan(a) - \tan(b)}{1 + \tan(a)\tan(b)} \\\\[6pt]
&\cot(a + b) = \frac{\cot(a)\cot(b) - 1}{\cot(a) + \cot(b)} \\\\[6pt]
&\cot(a - b) = \frac{\cot(a)\cot(b) + 1}{\cot(b) - \cot(a)}
\end{align}
\]

> These identities form the backbone of the entire body of trigonometric identities. The double-angle, half-angle, and prosthaphaeresis formulas are all derived from them through appropriate substitutions or algebraic manipulations.

## Double-angle

The double-angle formulas express the trigonometric functions of an angle \(2\theta\) in terms of the trigonometric functions of \(\theta\). For sine and cosine the following identities hold:

\[
\begin{align}
&\sin(2\theta) = 2\sin(\theta)\cos(\theta) \\\\[6pt]
&\cos(2\theta) = \cos^2(\theta) - \sin^2(\theta)
\end{align}
\]

The cosine double-angle formula admits two equivalent forms obtained by applying the Pythagorean identity \(\sin^2\theta + \cos^2\theta = 1\):

\[
\begin{align}
&\cos(2\theta) = 1 - 2\sin^2(\theta) \\\\[6pt]
&\cos(2\theta) = 2\cos^2(\theta) - 1
\end{align}
\]

The corresponding identities for tangent and cotangent are:

\[
\begin{align}
&\tan(2\theta) = \frac{2\tan(\theta)}{1 - \tan^2(\theta)} \\\\[6pt]
&\cot(2\theta) = \frac{\cot^2(\theta) - 1}{2\cot(\theta)}
\end{align}
\]


The derivation of the sine double-angle formula proceeds from the sum identity for the sine:

\[
\sin(a + b) = \sin(a)\cos(b) + \cos(a)\sin(b)
\]

Setting \(a = b = \theta\), the left-hand side becomes \(\sin(2\theta)\) and the right-hand side reduces to two identical terms:

\[
\sin(2\theta) = \sin(\theta)\cos(\theta) + \cos(\theta)\sin(\theta)
\]

Combining the two identical terms on the right gives the final result:

\[
\sin(2\theta) = 2\sin(\theta)\cos(\theta)
\]

The same reasoning applied to the sum identity for the cosine, with \(a = b = \theta\), yields the double-angle formula for the cosine.

## Example

Consider the integral:

\[
\int \frac{1 - \cos(2\theta)}{2}\\,d\theta
\]

The integrand contains a cosine of a doubled angle, which makes a direct computation awkward. The double-angle identity \(\cos(2\theta) = 1 - 2\sin^2(\theta)\) allows the numerator to be rewritten as:

\[
1 - \cos(2\theta) = 1 - \left(1 - 2\sin^2(\theta)\right) = 2\sin^2(\theta)
\]

Substituting this result in the original expression transforms the integrand into a single power of the sine:

\[
\int \frac{2\sin^2(\theta)}{2}\\,d\theta = \int \sin^2(\theta)\\,d\theta
\]

The identity has reduced the problem to the integration of \(\sin^2(\theta)\), which is a standard form. The same double-angle identity can now be applied in the opposite direction to linearise the square, writing:

\[\sin^2(\theta) = \frac{1 - \cos(2\theta)}{2}\]

The integral becomes elementary:

\[\int \sin^2(\theta)\\,d\theta = \frac{\theta}{2} - \frac{\sin(2\theta)}{4} + c\]

> The integral, which at first sight required a non-trivial technique, has been reduced to a sum of elementary antiderivatives through a single trigonometric identity.

## Half-angle formulas

The half-angle formulas express the trigonometric functions of \(\frac{\theta}{2}\) in terms of the trigonometric functions of \(\theta\). For sine and cosine the following identities hold:

\[
\begin{align}
&\sin\left(\frac{\theta}{2}\right) = \pm\sqrt{\frac{1 - \cos(\theta)}{2}} \\\\[6pt]
&\cos\left(\frac{\theta}{2}\right) = \pm\sqrt{\frac{1 + \cos(\theta)}{2}}
\end{align}
\]

The sign on the right-hand side is determined by the quadrant in which the half-angle \(\frac{\theta}{2}\) lies, and must be selected according to the geometric position of the angle on the unit circle.

The half-angle formulas for tangent and cotangent can be written either in radical form or in rational form. The rational form is generally preferred because it avoids the ambiguity of the sign:

\[
\begin{align}
&\tan\left(\frac{\theta}{2}\right) = \frac{\sin(\theta)}{1 + \cos(\theta)} = \frac{1 - \cos(\theta)}{\sin(\theta)} \\\\[6pt]
&\cot\left(\frac{\theta}{2}\right) = \frac{1 + \cos(\theta)}{\sin(\theta)} = \frac{\sin(\theta)}{1 - \cos(\theta)}
\end{align}
\]

> The derivation of the half-angle formulas follows from the two alternative forms of the cosine double-angle identity. Writing \(\cos(\theta) = 1 - 2\sin^2(\theta/2)\) and solving for \(\sin(\theta/2)\) yields the half-angle formula for the sine; the analogous manipulation on \(\cos(\theta) = 2\cos^2(\theta/2) - 1\) produces the half-angle formula for the cosine.

## Parametric formulas

The parametric formulas express the trigonometric functions of an angle \(\theta\) in terms of the single auxiliary variable:

\[
t = \tan\left(\frac{\theta}{2}\right)
\]

Using this substitution, sine and cosine take the rational form:

\[
\begin{align}
&\sin(\theta) = \frac{2t}{1 + t^2} \\\\[6pt]
&\cos(\theta) = \frac{1 - t^2}{1 + t^2}
\end{align}
\]

The corresponding expressions for tangent and cotangent are:

\[
\begin{align}
&\tan(\theta) = \frac{2t}{1 - t^2} \\\\[6pt]
&\cot(\theta) = \frac{1 - t^2}{2t}
\end{align}
\]

The substitution is valid whenever \(\theta \neq \pi + 2k\pi\) with \(k \in \mathbb{Z}\), since at those values the tangent of the half-angle is undefined. The practical importance of the parametric formulas lies in their ability to reduce a trigonometric expression to a rational function of a single algebraic variable, a property widely exploited in the integration of rational functions of sine and cosine through the Weierstrass substitution.

## Werner's formulas

Werner's formulas transform the product of two trigonometric functions into a sum or difference of trigonometric functions. The three identities are:

\[
\begin{align}
&\sin(\alpha)\sin(\beta) = \frac{1}{2}\\,[\cos(\alpha - \beta) - \cos(\alpha + \beta)] \\\\[6pt]
&\cos(\alpha)\cos(\beta) = \frac{1}{2}\\,[\cos(\alpha + \beta) + \cos(\alpha - \beta)] \\\\[6pt]
&\sin(\alpha)\cos(\beta) = \frac{1}{2}\\,[\sin(\alpha + \beta) + \sin(\alpha - \beta)]
\end{align}
\]

Each identity follows by adding or subtracting the appropriate pair of sum and difference formulas. For example, adding the expansions of \(\cos(\alpha - \beta)\) and \(\cos(\alpha + \beta)\) cancels the sine terms and leaves twice the product \(\cos(\alpha)\cos(\beta)\), from which the second identity is immediate. These formulas are particularly useful in the integration of products of trigonometric functions and in the analysis of the interference of waves in physics, where the product of two sinusoidal signals is naturally decomposed into components at the sum and difference frequencies.

## Prosthaphaeresis formulas

The prosthaphaeresis formulas perform the transformation opposite to Werner's: they rewrite a sum or difference of sines or cosines as a product of trigonometric functions. The four identities are:

\[
\begin{align}
&\sin(p) + \sin(q) = 2\sin\left(\frac{p+q}{2}\right)\cos\left(\frac{p-q}{2}\right) \\\\[6pt]
&\sin(p) - \sin(q) = 2\cos\left(\frac{p+q}{2}\right)\sin\left(\frac{p-q}{2}\right) \\\\[6pt]
&\cos(p) + \cos(q) = 2\cos\left(\frac{p+q}{2}\right)\cos\left(\frac{p-q}{2}\right) \\\\[6pt]
&\cos(p) - \cos(q) = -2\sin\left(\frac{p+q}{2}\right)\sin\left(\frac{p-q}{2}\right)
\end{align}
\]

These identities are derived from Werner's formulas by the substitution:

\[
\alpha = \frac{p+q}{2},\quad \beta = \frac{p-q}{2}
\]

so that \(p = \alpha + \beta\) and \(q = \alpha - \beta\). Replacing these values in Werner's identities and multiplying both sides by two yields the prosthaphaeresis formulas. Their name derives from the Greek words for addition and subtraction, and reflects the historical role they played in pre-logarithmic astronomy, where they were used to convert multiplications into additions and thus simplify numerical computation.

## Theorem (Identities follow from the unit-circle definitions)

An identity in one angle holds for all angles for which both sides are defined. The elementary ones are $\sin^2\theta + \cos^2\theta = 1$, $\tan\theta = \sin\theta/\cos\theta$, and $1 + \tan^2\theta = \sec^2\theta$. Proving an identity means transforming one side into the other by valid substitutions, not by asserting equality at sample values.

## Proof

Each identity is a consequence of the definitions: the point $(\cos\theta,\sin\theta)$ lies on $x^2 + y^2 = 1$, giving the Pythagorean identity; the tangent is the ratio of the coordinates; dividing the Pythagorean identity by $\cos^2\theta$ gives the secant form. A valid chain of equivalences then establishes any derived identity for all admissible $\theta$.

## Worked example

Prove $\frac{1 - \cos^2\theta}{\sin\theta} = \sin\theta$ for $\sin\theta \ne 0$.

**Step 1.** The numerator is $1 - \cos^2\theta = \sin^2\theta$ by the Pythagorean identity.

**Step 2.** The quotient is $\sin^2\theta/\sin\theta$.

**Step 3.** For $\sin\theta \ne 0$ this equals $\sin\theta$.

**Answer.** The identity holds wherever the left side is defined.

**Check.** At $\theta = \pi/2$ both sides are $1$, and at $\theta = \pi/6$ both are $1/2$.

### Counterexample

An identity proved by checking values is not proved at all, and the gap is real. The equation $\sin 2\theta = 2\sin\theta$ holds at $\theta = 0$ but fails at $\theta = \pi/4$, where the left side is $1$ and the right is $\sqrt2$. Sample checks can refute but never confirm, which is why the derivation must be symbolic.
