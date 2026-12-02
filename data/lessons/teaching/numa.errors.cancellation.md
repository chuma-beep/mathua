# Catastrophic Cancellation

**Cancellation:** the loss of leading significant digits when two nearly equal numbers are subtracted, which amplifies the relative error already present in the inputs.

## Subtracting close numbers

If two numbers agree in their first several digits, the subtraction cancels those digits and leaves a result made mostly of the digits that were uncertain. The absolute error is unchanged but the result is small, so the relative error blows up. The amplification is roughly the sum of the sizes divided by the size of the difference.

## Worked: a close difference

Subtracting nine hundred ninety nine from one thousand and one gives two, a result with one significant digit, while each input carried at least four. The amplification factor is two thousand divided by two, which is a thousand, so an input relative error of one part in a million becomes an output error of one part in a thousand.

## Avoiding cancellation

Cancellation is often avoidable by rearranging the algebra before computing. The quadratic formula is the classic case: the smaller root is computed through a difference of nearly equal quantities, but rewriting it as the product of the roots divided by the larger root removes the subtraction of close numbers. Good algorithms choose the stable form of a formula.

## Theorem (subtractive cancellation)

If $a$ and $b$ agree to $k$ leading digits, then $a-b$ loses those $k$ digits of relative accuracy: the computed difference has relative error about $u\cdot|a|/|a-b|$.

## Proof

The absolute error in each of $a$ and $b$ is about $u|a|$ and $u|b|$, so the difference inherits an absolute error of order $u|a|$. Dividing by the size $|a-b|$ of the result gives the stated amplification, which is large exactly when the two inputs nearly cancel.

## Worked example

Compute $1-\cos x$ at $x=10^{-8}$ two ways.
**Step 1.** Directly: $\cos(10^{-8})=0.99999999999999995$ stored as $1$, so the difference is $0$.
**Step 2.** By the identity $1-\cos x=2\sin^2(x/2)$: $2(5\times10^{-9})^2=5\times10^{-17}$.
**Step 3.** The true value is $x^2/2=5\times10^{-17}$, so the second route is exact to working precision.

**Answer.** $5\times10^{-17}$ from the stable form, $0$ from the naive one.

**Check.** The series $x^2/2-x^4/24=5\times10^{-17}-1.04\times10^{-34}$ agrees with the trigonometric form.

### Common mistake

Using the textbook formula literally for small arguments; algebraically equivalent forms differ by orders of magnitude in accuracy.
