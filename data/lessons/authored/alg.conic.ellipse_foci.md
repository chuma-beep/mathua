# Foci of an ellipse

An ellipse is the set of points whose distances to two fixed foci add to a constant. The major and minor axes determine where the foci lie.

## The defining sum

For an ellipse with semi-major axis \(a\), the sum of distances from any point to the two foci is \(2a\). This is independent of the point.

The major axis is the longer axis. Its half-length is \(a\), and the minor half-length is \(b\).

## Finding c

The foci are at distance \(c\) from the center, where \(c^2=a^2-b^2\). For an ellipse, \(c<a\).

If the larger denominator is under \(y^2\), the major axis is vertical and the foci lie on the \(y\)-axis.

## Checking the numbers

A Pythagorean triple such as \((a,b,c)=(5,3,4)\) makes the arithmetic exact. Then \(c^2=25-9=16\) and \(c=4\).

The foci always lie inside the ellipse because \(c<a\). A value of \(c\) larger than \(a\) signals an arithmetic or axis error.

The focal distance is always smaller than the semi-major axis. Equality would collapse the ellipse onto a line segment.

## Theorem (foci of an ellipse)

For $\dfrac{x^2}{a^2}+\dfrac{y^2}{b^2}=1$ with $a>b>0$, the foci are $(\pm c,0)$ with $c^2=a^2-b^2$, and every point on the ellipse has distances to the foci summing to $2a$.

## Proof

Let $P=(x,y)$ lie on the ellipse and compute the sum of distances to $(\pm c,0)$. Squaring and using $y^2=b^2(1-x^2/a^2)$ reduces the sum to $2a$ precisely when $c^2=a^2-b^2$; conversely that choice makes the sum constant, which is the defining focal property.

## Worked example

Find the foci of $\dfrac{x^2}{25}+\dfrac{y^2}{9}=1$.

**Step 1.** $a=5$, $b=3$.

**Step 2.** $c^2=25-9=16$, so $c=4$.

**Step 3.** The major axis is horizontal, so the foci are $(\pm4,0)$.

**Answer.** $(\pm4,0)$, with focal sum $2a=10$.

**Check.** At $(5,0)$ the distances are $1$ and $9$, summing to 10; at $(0,3)$ each is $\sqrt{16+9}=5$, summing to 10.

### Common mistake

Using $c^2=a^2+b^2$, which belongs to the hyperbola, and placing the foci outside the ellipse.
