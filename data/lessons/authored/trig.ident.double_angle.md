# The double-angle formulas

## Two angles that are the same

Writing \(2\theta\) does not introduce a new angle. It asks for the sine or cosine at an angle that
happens to be twice one you have already described, and the double-angle formulas answer it from
the single-angle ratios alone.

So the input is a ratio at \(\theta\) and the output is a ratio at \(2\theta\), with no need to know
\(\theta\) itself.

## Sine and cosine of twice an angle

The two formulas come from adding \(\theta\) to itself in the sum formulas. For sine the result is
\(\sin(2\theta) = 2\sin\theta\cos\theta\), and for cosine it is
\(\cos(2\theta) = \cos^{2}\theta - \sin^{2}\theta\).

Both are written entirely in terms of the single-angle ratios. Given \(\sin\theta = 3/5\) on a
right triangle, the adjacent side is 4, so \(\cos\theta = 4/5\) and
\(\sin(2\theta) = 2 \cdot 3/5 \cdot 4/5 = 24/25\).

## Signs after doubling

The acute angle in the input does not make the output positive. Doubling can carry \(2\theta\) past
\(90^{\circ}\), where the cosine turns negative, and the formula reports that sign because it
subtracts one square from the other.

That is a common trap when the triangle is drawn for the original angle. The picture is a real
triangle, but \(2\theta\) is not an angle of it, and the signs come from the formula rather than
from the triangle.

## Theorem (Double-angle formulas)

$\sin 2\theta = 2\sin\theta\cos\theta$, $\cos 2\theta = \cos^2\theta - \sin^2\theta = 2\cos^2\theta - 1 = 1 - 2\sin^2\theta$, and $\tan 2\theta = \frac{2\tan\theta}{1 - \tan^2\theta}$.

## Proof

Set $\alpha = \beta = \theta$ in the addition formulas. The three forms of the cosine identity follow by replacing $\sin^2$ or $\cos^2$ through the Pythagorean relation. The tangent formula is the quotient of sine and cosine doubled, simplified.

## Worked example

Given $\sin\theta = 3/5$ with $\theta$ acute, find $\sin 2\theta$ and $\cos 2\theta$.

**Step 1.** $\cos\theta = 4/5$ by the Pythagorean identity.

**Step 2.** $\sin 2\theta = 2\cdot(3/5)(4/5) = 24/25$.

**Step 3.** $\cos 2\theta = 16/25 - 9/25 = 7/25$.

**Answer.** $\sin 2\theta = 24/25$ and $\cos 2\theta = 7/25$.

**Check.** The squares sum to $(576 + 49)/625 = 1$, as required, and $2\theta$ is acute with $\sin 2\theta \approx 0.96$, consistent.

### Counterexample

$\sin 2\theta \ne 2\sin\theta$, and the error grows with the angle. At $\theta = \pi/4$ the left side is $\sin(\pi/2) = 1$ while the right is $2\cdot\sqrt2/2 = \sqrt2 \approx 1.414$. The doubling applies to the argument, not to the value, and only the product formula is correct.
