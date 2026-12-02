# Eccentricity of a Conic

## A measure of shape

Eccentricity describes how far a conic departs from a circle.
A circle has eccentricity zero.
The value is the same for every point on the curve.

Eccentricity compares the distance to the focus with the distance to the directrix. A small value keeps the curve close to circular, while a value near one stretches it into a long ellipse.

## Ellipses and hyperbolas

For an ellipse e = c / a with c^2 = a^2 - b^2.
For a hyperbola e = c / a with c^2 = a^2 + b^2.
An ellipse has e between zero and one, and a hyperbola has e above one.

For an ellipse the foci lie inside the curve, so c is smaller than a. For a hyperbola the foci lie outside the branches, so c is larger than a. The two formulas for c differ by a single sign.

## The parabola case

A parabola has eccentricity exactly one.
Every point on a parabola is equally far from the focus and the directrix.
The eccentricity therefore distinguishes all three conic types.

The parabola is the boundary case because its focus and directrix are equally distant at every point. That equality is exactly the statement e = 1. Classifying a conic by eccentricity therefore rests on one definition rather than on three separate rules.

## Theorem (eccentricity measures shape)

With $e=c/a$, an ellipse has $0\le e<1$ and a hyperbola $e>1$; for a fixed $e$ all such conics are similar, and the polar form about a focus is $r=\frac{ep}{1\pm e\cos\theta}$.

## Proof

Scaling any conic by $\lambda$ multiplies $a$ and $c$ by $\lambda$, so $e$ is unchanged: it is scale invariant. In the ellipse, $b^2=a^2(1-e^2)$ shows $e\to1$ flattens the minor axis towards zero, and $e=0$ forces $b=a$, a circle. The polar formula follows from $d(P,\text{focus})=e\,d(P,\text{directrix})$.

## Worked example

Take $\frac{x^2}{25}+\frac{y^2}{16}=1$.

**Step 1.** $a=5$, $c=\sqrt{25-16}=3$, so $e=3/5=0.6$.

**Step 2.** The hyperbola $\frac{x^2}{25}-\frac{y^2}{16}=1$ has $c=\sqrt{41}$, $e=\sqrt{41}/5\approx1.2806$.

**Step 3.** Both are scale copies of the conics with $a=1$ and the same $e$, since dividing all lengths by $5$ preserves the ratios.

**Answer.** $e=0.6$ for the ellipse, $1.2806$ for the hyperbola.

**Check.** $e\to0$ must give a circle: with $e=0$, $b^2=a^2$, and indeed $\frac{x^2}{25}+\frac{y^2}{25}=1$ is a circle of radius $5$.

### Common mistake

Using $e=b/a$. For the ellipse above $b/a=4/5=0.8$, which is not the eccentricity and does not classify the curve.
