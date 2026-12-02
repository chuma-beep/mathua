# Classifying a General Conic

**General conic:** An equation $Ax^2 + Bxy + Cy^2 + Dx + Ey + F = 0$. The discriminant $B^2 - 4AC$ decides the type: negative for an ellipse (or circle), zero for a parabola, positive for a hyperbola.

## The discriminant decides the type

The sign of $B^2 - 4AC$ is invariant under rotation of the axes, so it classifies the conic even when the cross term $Bxy$ is present. The circle is the special ellipse with $A = C$ and $B = 0$; a degenerate case can collapse to a point or a pair of lines.

## Worked: ellipse, parabola and hyperbola

1. $2x^2 + 3xy + 4y^2 + \cdots = 0$ has $B^2 - 4AC = 9 - 32 = -23$, so it is an ellipse.
2. $x^2 + 2xy + y^2 + \cdots = 0$ has $4 - 4 = 0$, so it is a parabola.
3. $x^2 - y^2 + \cdots = 0$ has $0 + 4 = 4$, so it is a hyperbola.

## Rotation and the cross term

A nonzero $B$ means the axes of the conic are rotated relative to the coordinate axes. Rotating by the angle that removes the cross term puts the equation in standard form, and the discriminant is unchanged by that rotation. That invariance is why the sign alone is enough to classify the curve.

## Theorem (classifying a general conic)

For $Ax^2+Bxy+Cy^2+Dx+Ey+F=0$, the sign of $B^2-4AC$ decides the type: negative is an ellipse (or circle when $A=C$ and $B=0$), zero a parabola, positive a hyperbola, provided the equation is non-degenerate.

## Proof

A rotation by $\theta$ with $\tan 2\theta=B/(A-C)$ removes the cross term, and $B^2-4AC$ is invariant under rotation and translation, so the classification can be read after rotating to axes where the equation is $A'x'^2+C'y'^2+\cdots=0$. There the sign of $A'C'$ alone separates the three cases, and $B^2-4AC=-4A'C'$.

## Worked example

Classify $4x^2+9y^2-16x+18y-11=0$.

**Step 1.** $A=4$, $B=0$, $C=9$, so $B^2-4AC=-144<0$: an ellipse.

**Step 2.** Complete squares: $4(x^2-4x)+9(y^2+2y)=11$, that is $4(x-2)^2+9(y+1)^2=11+16+9=36$.

**Step 3.** Divide by $36$: $\frac{(x-2)^2}{9}+\frac{(y+1)^2}{4}=1$, centre $(2,-1)$, $a=3$, $b=2$.

**Answer.** An ellipse with centre $(2,-1)$ and semiaxes $3$ and $2$.

**Check.** The point $(5,-1)$ gives $4\cdot25+9\cdot1-16\cdot5+18(-1)-11=100+9-80-18-11=0$, and the standard form gives $(5-2)^2/9=1$ with $0$ in the $y$ term, so it is the right vertex.

### Common mistake

Ignoring the linear terms and reading the centre as the origin. The classification survives translation; the centre does not.
