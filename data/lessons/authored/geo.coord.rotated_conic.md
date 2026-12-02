# Rotations of conics

Rotating the plane changes the coefficients of a conic but preserves its shape. The discriminant and the trace are invariants.

## The quadratic form

A general conic has quadratic, linear and constant terms, and a rotation mixes only the quadratic coefficients.

## Invariants

The trace and the determinant of the quadratic matrix survive a rotation, so the conic type does not change.

## Right angles

A rotation by a right angle exchanges the squared terms and changes the sign of the cross term.

To check your understanding, collect quadratic terms, add the diagonal and swap squared terms.

Rotation is a change of coordinates, not a change of the curve.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Rotated conics)

A general second-degree equation Ax² + Bxy + Cy² + Dx + Ey + F = 0 is a conic whose type is determined by B² − 4AC, and the cross term disappears after rotating by angle θ with tan 2θ = B/(A − C).

## Derivation

The discriminant B² − 4AC is invariant under rotation and classifies the conic as ellipse, parabola or hyperbola. Choosing θ to zero the cross term leaves a standard form whose axes are the rotated ones.

## Worked example

Classify x² + 4xy + y² = 1. **Step 1.** B² − 4AC = 16 − 4 = 12 > 0. **Step 2.** A hyperbola. **Step 3.** The rotation angle satisfies tan 2θ = 4/0, so θ = 45°. **Answer.** A hyperbola with axes at 45°. **Check.** Rotating by 45° gives 3u² − v² = 1, a hyperbola, confirming the classification.
