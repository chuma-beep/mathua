# The arctangent addition formula

The tangent addition formula gives the tangent of a sum of two arctangents. Its numerator and denominator are simple combinations of the two inputs, but the quadrant needs care.

## The tangent addition formula

For arctan a plus arctan b, the tangent of the sum is a plus b divided by one minus ab. The numerator is the sum of the two inputs. The denominator is one minus their product.

## The denominator and the quadrant

The denominator can be positive, zero or negative. A zero denominator means the sum is plus or minus pi over two. A negative denominator signals that the principal arctangent value needs a quadrant correction.

## When the correction is needed

For positive a and b, the sum stays strictly between negative pi over two and pi over two exactly when ab is less than one. When ab is at least one, the sum reaches or crosses the boundary and the correction code is one.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context.

## Theorem (Machin-type arctangent identities)

Identities of the form $\frac{\pi}{4} = 4\arctan\frac15 - \arctan\frac{1}{239}$ express $\pi$ as a finite combination of arctangents, and are proved by repeated application of the addition formula.

## Proof

Apply the addition formula twice to compute $\arctan(1/5) + \arctan(1/5) = \arctan(5/12)$ and then again to reach $\arctan(120/119)$, which exceeds $\pi/4$; combining with $\arctan(1/239)$ by the subtraction form gives exactly $\tan(\pi/4) = 1$. Since all the partial sums stay in the principal range, the arctangent identity holds without correction.

## Worked example

Verify the first step numerically.

**Step 1.** $\arctan(1/5) \approx 0.19740$.

**Step 2.** Doubling gives $0.39479$, and $\arctan(5/12) \approx 0.39479$.

**Step 3.** The agreement confirms the addition formula in this range.

**Answer.** $\arctan(1/5) + \arctan(1/5) = \arctan(5/12)$.

**Check.** $\tan(2\arctan(1/5)) = \frac{2/5}{1 - 1/25} = \frac{10}{24} = \frac{5}{12}$, matching.

### Counterexample

The rapid convergence of the series for $\arctan(1/5)$ does not make the identity exact under floating point, and truncating early gives digits that look right but are not certified. The Machin formula is used with rigorous interval arithmetic for exactly this reason; a naive summation can produce a value of $\pi$ wrong in the last digits while appearing consistent.
