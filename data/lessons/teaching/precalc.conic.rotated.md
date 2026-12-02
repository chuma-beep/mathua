# Rotated Conic Sections

## When axes are tilted

A rotated conic contains an xy term.
The shape is the same as an unrotated conic.
The coordinate axes no longer line up with the conic axes.

The xy term appears when the conic axes are not parallel to the coordinate axes. Rotating the coordinate system aligns the axes with the conic and removes that term. The shape itself does not change during the rotation.

## The discriminant

For Ax^2 + Bxy + Cy^2 + Dx + Ey + F = 0 compute B^2 - 4AC.
A negative value means an ellipse.
Zero means a parabola and a positive value means a hyperbola.

The discriminant is unchanged by rotation, which is why it can classify the conic before any angle is found. Its sign records whether the quadratic part is positive definite, degenerate or indefinite. That is the algebraic reason the three conic types separate.

## Finding the angle

The rotation angle satisfies tan(2 theta) = B / (A - C).
Rotating by that angle removes the xy term.
After rotation the conic can be read in standard form.

The double-angle formula connects the coefficient B and the difference A - C to the rotation angle. Once the angle is known the new coordinates can be substituted and the conic written in standard form. In practice one finds 2 theta first because the tangent is simpler than the half-angle expressions.

## Theorem (removing the cross term)

The substitution $x=x'\cos\theta-y'\sin\theta$, $y=x'\sin\theta+y'\cos\theta$ with $\tan 2\theta=\frac{B}{A-C}$ removes the $x'y'$ term from $Ax^2+Bxy+Cy^2$.

## Proof

Substituting and collecting the cross term gives $B'=(C-A)\sin2\theta+B\cos2\theta$, which vanishes exactly when $\tan2\theta=B/(A-C)$. When $A=C$ the required angle is $\theta=\pi/4$, since then $B'=B\cos2\theta$ vanishes at $\theta=\pi/4$.

## Worked example

Rotate $xy=1$.

**Step 1.** $A=0$, $B=1$, $C=0$, so $A=C$ and $\theta=\pi/4$.

**Step 2.** With $x=(x'-y')/\sqrt2$ and $y=(x'+y')/\sqrt2$, the product is $(x'^2-y'^2)/2$.

**Step 3.** The equation becomes $x'^2-y'^2=2$, a hyperbola opening along the rotated axes.

**Answer.** $\frac{x'^2}{2}-\frac{y'^2}{2}=1$, rotated by $45^\circ$.

**Check.** The point $(1,1)$ satisfies $xy=1$ and has coordinates $x'=\sqrt2$, $y'=0$ in the rotated frame, where $2-0=2$.

### Common mistake

Rotating by $2\theta$ instead of $\theta$: the formula names the double angle, so $\tan2\theta=1$ means $\theta=\pi/8$ only when $A-C\neq0$ and $B=1$; here $2\theta=\pi/2$.
