# Completing the square for circles

A circle written in general form reveals its centre and radius after completing the square in both variables. The process turns a quadratic expression into a squared binomial plus a constant.

## Completing the square

Group the x terms and the y terms, add and subtract the square of half each linear coefficient, then collect the constants.

## Reading the centre

The completed form shows the centre as the numbers subtracted from x and y, with signs reversed from the parentheses.

## The radius

The constant on the right is the square of the radius, so the radius is its positive square root. A negative constant means no real circle.

To check your understanding, group the terms, read the shifts and isolate the constant.

A circle needs equal coefficients on x squared and y squared before completing the square.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (completing the square for a circle)

The equation $x^2+y^2+Dx+Ey+F=0$ describes a circle exactly when $\frac{D^2+E^2}{4} - F > 0$, with centre $\left(-\frac{D}{2},-\frac{E}{2}\right)$ and radius $\sqrt{\frac{D^2+E^2}{4}-F}$.

## Proof

Complete the square in each variable: $x^2+Dx = \left(x+\frac{D}{2}\right)^2 - \frac{D^2}{4}$ and likewise for $y$. Substituting gives
$\left(x+\frac{D}{2}\right)^2 + \left(y+\frac{E}{2}\right)^2 = \frac{D^2+E^2}{4} - F$.
A sum of two squares equals a real number, so a non-empty locus requires the right side to be positive, and then the equation says the distance from $\left(-\frac{D}{2},-\frac{E}{2}\right)$ equals the square root of that number.

## Worked example

Describe the locus $x^2+y^2-6x+4y-12=0$.

**Step 1.** Group: $(x^2-6x) + (y^2+4y) = 12$.

**Step 2.** Complete each square: $(x-3)^2 - 9$ and $(y+2)^2 - 4$, so $(x-3)^2+(y+2)^2 = 12+9+4 = 25$.

**Step 3.** Read off centre $(3,-2)$ and radius $5$.

**Answer.** A circle of radius $5$ centred at $(3,-2)$.

**Check.** The point $(8,-2)$ lies on the circle, and substituting gives $64+4-48-8-12 = 0$. Correct.

### Common mistake

Adding the completed squares to the right side but forgetting the constants already moved there. Both $-\frac{D^2}{4}$ and $-\frac{E^2}{4}$ must be added back, along with $F$.
