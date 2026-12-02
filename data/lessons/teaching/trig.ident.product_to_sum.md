# Product-to-Sum Formulas

**Product-to-sum:** identities that rewrite a product of sines and cosines as a sum or difference of sines and cosines, trading multiplication for addition.

## The three products

Three identities cover every product of two trigonometric factors. The product of a sine and a cosine is half the sum of the sine of the sum and the sine of the difference. The product of two cosines is half the sum of the cosine of the difference and the cosine of the sum. The product of two sines is half the cosine of the difference minus the cosine of the sum. Each is read directly from the sum and difference formulas by adding or subtracting them, which is why the factors of one half appear.

## Reading the formulas

The pattern to remember is that a product of different functions becomes a sum of sines, and a product of like functions becomes a difference or sum of cosines. The arguments are always the sum and the difference of the two original angles, in that order for the cosine of a difference and in either order for the rest. Signs follow from the subtraction: the sine product carries a minus, because the two sum formulas subtract in the opposite order from the cosine case.

## Where they are used

Products of trigonometric functions appear whenever two oscillations multiply, as in amplitude modulation, beats between two sound waves, and the integrands of products of sines and cosines. Converting to a sum turns an integral of a product into a sum of integrals that the basic rules handle immediately. The same conversion explains beats: the product of two nearby frequencies becomes a fast oscillation whose amplitude is a slow cosine, and the slow factor is the beat.

## Theorem (Product-to-sum formulas)

$\sin A\cos B = \frac12[\sin(A+B) + \sin(A-B)]$, $\cos A\cos B = \frac12[\cos(A-B) + \cos(A+B)]$, and $\sin A\sin B = \frac12[\cos(A-B) - \cos(A+B)]$.

## Proof

Add and subtract the sum and difference formulas for sine: $\sin(A+B) \pm \sin(A-B) = 2\sin A\cos B$ with the appropriate combination, giving the first identity. The cosine additions give the second, and the sine subtraction gives the third.

## Worked example

Convert $\sin 75^\circ\cos 15^\circ$ to a sum.

**Step 1.** Apply the first formula with $A = 75^\circ$, $B = 15^\circ$.

**Step 2.** This gives $\frac12[\sin 90^\circ + \sin 60^\circ]$.

**Step 3.** So the product equals $\frac12[1 + \sqrt3/2] \approx 0.933$.

**Answer.** $\sin 75^\circ\cos 15^\circ = \frac12 + \frac{\sqrt3}{4}$.

**Check.** Directly, $\sin 75^\circ \approx 0.966$ and $\cos 15^\circ \approx 0.966$, whose product is about $0.933$, matching.

### Counterexample

The product-to-sum identity is not the addition formula, and confusing the two loses a factor. $\sin A\cos B \ne \sin A + \sin B$: at $A = B = \pi/2$ the product is $0$ while the sum is $2$. The conversion goes through a sum of two sine terms with a factor $\frac12$, and dropping either detail changes the value.
