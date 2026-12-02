# Polar equations of conics

A conic with a focus at the pole has a simple polar equation. The eccentricity and the directrix distance determine the shape.

## Polar form of a conic

The equation r equals e d divided by one plus e cosine theta describes a conic with focus at the pole. The numerator sets the scale and the denominator controls the shape. A different trigonometric function rotates the conic.

## Eccentricity and directrix

Eccentricity below one gives an ellipse. Eccentricity equal to one gives a parabola and eccentricity above one gives a hyperbola. The directrix distance d fixes the size.

## Reading the denominator

At theta equal to zero the denominator is one plus e. The radius is largest there for an ellipse. The denominator vanishes at an asymptote direction for a hyperbola.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (focus at the pole)

A conic with focus at the pole, eccentricity $e$ and directrix $x=p$ has equation $r=\frac{ep}{1+e\cos\theta}$; with directrix $x=-p$ the sign becomes minus.

## Proof

The distance from $(r,\theta)$ to the pole is $r$, and the distance to the line $x=p$ is $p-r\cos\theta$ for $r\cos\theta\le p$. Setting $r=e(p-r\cos\theta)$ and solving gives $r(1+e\cos\theta)=ep$. A focus at the pole is exactly the hypothesis that ties the two distances by the factor $e$.

## Worked example

Take $e=\frac12$ and $p=4$, so $r=\frac{2}{1+\frac12\cos\theta}$.

**Step 1.** At $\theta=0$: $r=\frac{2}{1.5}=\frac43$.

**Step 2.** At $\theta=\pi$: $r=\frac{2}{0.5}=4$.

**Step 3.** The vertices are at distances $\frac43$ and $4$ along the axis, so $2a=\frac{16}{3}$ and $a=\frac83$, while $c=ea=\frac43$.

**Answer.** An ellipse with $a=\frac83$, $c=\frac43$, foci $\frac43$ from the centre; the pole is one focus.

**Check.** $b^2=a^2-c^2=\frac{64}{9}-\frac{16}{9}=\frac{48}{9}$, and the semilatus rectum $b^2/a=\frac{48/9}{8/3}=2$, matching $ep=2$.

### Common mistake

Writing $r=\frac{p}{1+e\cos\theta}$: the numerator is $ep$, and dropping $e$ changes both the scale and the shape.
