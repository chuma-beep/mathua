# Unit Vectors

## Length of a vector

The length of (a, b) is the square root of a^2 + b^2.
Length is always zero or positive.
A vector of length 1 is called a unit vector.

Length comes from the distance formula, so a vector and the arrow from the origin to its tip have the same length. Squaring the components removes negative signs before they are added.

## Dividing by the length

Divide each component by the length to get a unit vector.
The result points in the same direction as the original vector.
Check the result by squaring its components and adding them.

Normalising a vector keeps its direction and changes only its length. If the original vector is zero the division is impossible, so the zero vector has no unit direction. For every other vector the result has length one.

## Direction angles

A unit vector at angle theta is (cos theta, sin theta).
The components are the cosine and sine of the direction angle.
This form links vectors to polar coordinates.

The pair (cos theta, sin theta) is the unit vector at angle theta. Reading a direction as an angle and as a pair of components therefore uses the same information in two forms. This connection is used later for polar coordinates and for resolving forces.

## Theorem (normalising a vector)

Every nonzero $\mathbf v$ has exactly one unit vector in its direction, $\mathbf u=\mathbf v/|\mathbf v|$.

## Proof

First, $|\mathbf v/|\mathbf v||=|\mathbf v|/|\mathbf v|=1$ because scaling a vector scales its magnitude. Second, if $\mathbf u$ is any unit vector with $\mathbf u=c\mathbf v$, then $1=|\mathbf u|=|c||\mathbf v|$ gives $|c|=1/|\mathbf v|$, and positive scaling is required to keep the direction, so $c=1/|\mathbf v|$.

## Worked example

Normalise $\mathbf v=(3,4)$.

**Step 1.** Magnitude: $|\mathbf v|=\sqrt{9+16}=5$.

**Step 2.** Divide: $\mathbf u=(3/5,\ 4/5)=(0.6,0.8)$.

**Answer.** $\mathbf u=(0.6,0.8)$.

**Check.** $0.6^2+0.8^2=0.36+0.64=1$, so the result has unit length.

### Common mistake

Dividing only one component leaves a vector that still points in a different direction; the scale factor is one number applied to all components.
