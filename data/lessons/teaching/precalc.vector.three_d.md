# Vectors in Three Dimensions

## Components and length

A three-dimensional vector has three components.
Its length uses the sum of three squares.
The length formula extends the two-dimensional distance formula.

A point in space needs three coordinates, so a displacement also needs three components. The distance formula extends by adding a third squared difference under the square root.

## Operations

Addition and scalar multiplication work component by component.
The dot product multiplies matching components and adds the results.
A zero dot product means the vectors are perpendicular.

The dot product in three dimensions follows the same pattern as in two dimensions. It measures how much of one vector lies along another and produces a single number. Perpendicular vectors have a dot product of zero just as they do in the plane.

## Geometry in space

A vector gives a direction and a length in space.
The difference of two position vectors gives a displacement.
Lengths and angles follow the same rules as in the plane.

Three-dimensional vectors describe velocity, force and displacement in physical space. The same algebra used for plane vectors therefore carries over without new rules. Coordinates, lengths and angles remain the basic tools for analysing motion in space.

## Theorem (distance in space)

For points $P=(x_1,y_1,z_1)$ and $Q=(x_2,y_2,z_2)$,
$$|PQ|=\sqrt{(x_2-x_1)^2+(y_2-y_1)^2+(z_2-z_1)^2}.$$

## Proof

Apply Pythagoras twice: the projection of $PQ$ onto the $xy$-plane has length $\sqrt{\Delta x^2+\Delta y^2}$, and that segment together with the vertical displacement $\Delta z$ forms a right triangle whose hypotenuse is $|PQ|$.

## Worked example

Take $P=(1,2,3)$ and $Q=(4,-2,5)$.

**Step 1.** Differences: $\Delta x=3$, $\Delta y=-4$, $\Delta z=2$.

**Step 2.** Squares: $9$, $16$, $4$.

**Step 3.** Sum and root: $\sqrt{29}\approx5.385$.

**Answer.** $|PQ|=\sqrt{29}\approx5.385$.

**Check.** The planar part alone is $5$, and the vertical rise $2$ gives $\sqrt{25+4}=\sqrt{29}$, as required.

### Common mistake

Using only two coordinates computes a shadow length, not the distance; the height must enter the sum of squares.
