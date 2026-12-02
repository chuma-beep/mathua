# The plane dot product

The dot product multiplies matching components and adds the products. It measures how much two displacements point the same way.

## The formula

For vectors (a,b) and (c,d), the dot product is ac+bd, a single number rather than a vector.

## Perpendicularity

Two nonzero vectors are perpendicular exactly when their dot product is zero, because the cosine of a right angle vanishes.

## The cosine

Dividing the dot product by both lengths gives the cosine of the angle between the vectors.

To check your understanding, multiply matching components, set the dot product to zero and divide by both lengths.

The dot product turns two displacements into one number, and that number carries the angle.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Dot product)

For vectors u and v, u·v = u₁v₁ + u₂v₂ = |u||v|cosθ, so perpendicular vectors have zero dot product.

## Derivation

Apply the law of cosines to the triangle formed by u, v and u − v, then expand the squared length in components. Comparing the two expressions gives the identity.

## Worked example

Find the angle between (1,2) and (3,−1). **Step 1.** Dot 3 − 2 = 1. **Step 2.** Magnitudes √5 and √10. **Step 3.** cosθ = 1/√50, θ ≈ 81.9°. **Answer.** About 81.9°. **Check.** A small positive dot product gives an angle just under 90°, as found.
