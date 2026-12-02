# Composition of transformations

## Applying transformations in order

A composition applies one transformation and then another. The order matters for rotations and reflections, and it can matter for translations combined with other maps.

Write the image after the first transformation before applying the second. Keeping an intermediate point prevents the two steps from being merged incorrectly.

## Inverse compositions

To undo a composition, undo the last transformation first and then the first one. The inverse of a composition is the composition of the inverses in reverse order.

Check an inverse by composing it with the original transformation. The result should return every point to itself.

## Coordinates and fixed points

A fixed point is unchanged by the transformation. Translations have no fixed points, while rotations and reflections can have fixed points or fixed lines. Coordinates make these properties easy to test.

A composition of two translations is another translation. A composition of two reflections can be a translation or a rotation, depending on whether the mirror lines are parallel or intersecting.

## Theorem (Composing transformations)

Composition applies one transformation after another, and the order matters; two reflections in parallel lines give a translation, and in intersecting lines a rotation.

## Derivation

Reflecting twice across parallel lines moves each point by twice the distance between the lines, in the perpendicular direction. Reflecting twice across intersecting lines rotates by twice the angle between them. Non-commutativity follows because the two orders give different centres or directions.

## Worked example

Reflect across x = 0 then x = 2. What single transformation results? **Step 1.** Parallel lines 2 apart. **Step 2.** Twice the distance is 4. **Step 3.** The direction is perpendicular, along x. **Answer.** A translation by (4,0). **Check.** (1,0) reflects to (−1,0) then to (5,0), a shift of 4.
