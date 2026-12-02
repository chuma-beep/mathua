# The norm of a vector

## The squared length

The length of a vector is the square root of the sum of its squared components, and its square is that sum:

\[
\|v\|^2 = v \cdot v.
\]

For the vector with components 3 and 4 the squared length is 25 and the length is 5. Working with the square avoids the root, and any comparison of lengths can be made with the squares because squaring is increasing for positive numbers.

## Why squared

The squared length is a dot product, so it is bilinear: it can be expanded, differentiated and combined with the rest of the algebra. The norm itself is not, which is why computations are usually carried out squared and the root is taken only at the end.

That is the same reason a distance formula uses squared differences before the square root, and why a nearest-neighbour search compares squares.

## In any dimension

The same sum of squared components defines the length in any number of dimensions, so the concept does not need a separate formula per dimension. That is what makes the norm the first example of an inner product, whose axioms are exactly the properties this sum has.

A norm of zero means every component is zero, and that only holds because the sum of squares cannot cancel.

## Theorem (the norm comes from the dot product)

For $v\in\mathbb R^n$, $\|v\|^2=v\cdot v=\sum_i v_i^2$, and $\|v\|\ge0$ with equality only at $v=0$.

## Proof

Expand $v\cdot v=\sum_i v_i^2$, a sum of squares of real numbers, hence nonnegative; it vanishes only when every $v_i=0$. Taking square roots gives the norm, and the identity $\|v\|^2=v\cdot v$ is what makes the norm compatible with the inner product.

## Worked example

Compute the length of $v=(3,-1,2)$.

**Step 1.** $v\cdot v=9+1+4=14$.

**Step 2.** $\|v\|=\sqrt{14}=3.7417$.

**Step 3.** The unit vector in that direction is $v/\sqrt{14}=(0.8018,-0.2673,0.5345)$.

**Answer.** $\|v\|=\sqrt{14}\approx3.7417$.

**Check.** The unit vector has squared length $(9+1+4)/14=1$.

### Common mistake

Using $\sum|v_i|$ instead of the square root of the sum of squares; for this vector that would give $6$, which does not satisfy the parallelogram law.
