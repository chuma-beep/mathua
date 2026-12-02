# Translated conic equations

A conic can be moved without changing its shape. Replacing \(x\) by \(x - h\) and \(y\) by \(y - k\) translates the graph so that its center moves from the origin to \((h, k)\).

## Reading the center

The standard ellipse
\[
\frac{x^2}{a^2} + \frac{y^2}{b^2} = 1
\]
is centered at the origin. The translated ellipse
\[
\frac{(x - h)^2}{a^2} + \frac{(y - k)^2}{b^2} = 1
\]
is centered at \((h, k)\). Each squared term vanishes at the corresponding coordinate of the center. For example,
\[
\frac{(x - 3)^2}{25} + \frac{(y + 2)^2}{9} = 1
\]
is centered at \((3, -2)\). The plus sign inside the second square means the center has \(y = -2\), not \(y = 2\).

## The standard form

To read a translated conic, compare each numerator with the pattern \((x - h)^2\) and \((y - k)^2\). A term \((x + 4)^2\) is \((x - (-4))^2\), so its center coordinate is \(-4\). The denominators give the squares of the semi-axes, so \(a\) and \(b\) are the positive square roots of those denominators.

## Center coordinates and sums

Once the center \((h, k)\) is known, questions about the center reduce to arithmetic. The sum of the coordinates is \(h + k\), and the midpoint of the major axis is the same point. Translation changes the center but not the lengths \(a\) and \(b\), so the shape and orientation stay fixed.

## Theorem (translating a conic)

Replacing $x$ by $x-h$ and $y$ by $y-k$ moves a conic's centre from the origin to $(h,k)$ without changing its shape, so completing the square in a general equation reveals the centre.

## Proof

The substitution is a translation of coordinates, an isometry, so distances and hence all lengths such as semi-axes are preserved. Every point $(x,y)$ of the translated curve corresponds to $(x-h,y-k)$ of the original, so the centre moves accordingly and the quadratic coefficients are untouched.

## Worked example

Describe $x^2+4x+y^2-2y=4$.

**Step 1.** Complete the square in $x$: $(x+2)^2-4$.

**Step 2.** In $y$: $(y-1)^2-1$.

**Step 3.** So $(x+2)^2+(y-1)^2=9$.

**Answer.** Circle of radius 3 centred at $(-2,1)$.

**Check.** The point $(1,1)$ is 3 units right of the centre and satisfies $9+4+1-2=12$... evaluating $1+4+1-2=4$, as required.

### Common mistake

Reading the centre directly from the linear coefficients as $(-4,2)$, which forgets the halving in completing the square.
