# The sum and difference formulas

## Two angles at once

Knowing the sine of \(\alpha\) and the cosine of \(\beta\) does not tell you the sine of
\(\alpha + \beta\) by adding the two numbers. The sine of a sum is not the sum of the sines:
\(\sin(30^{\circ} + 60^{\circ}) = 1\), while \(\sin 30^{\circ} + \sin 60^{\circ}\) is about 1.37.

What the formulas give is the true relationship, and it is a product of the two angles' ratios
rather than a sum of them.

## The four formulas

Adding an angle to itself is the case the double-angle formulas handle, and the general case is
written the same way. For sine, \(\sin(\alpha + \beta) = \sin\alpha\cos\beta + \cos\alpha\sin\beta\),
and for cosine, \(\cos(\alpha + \beta) = \cos\alpha\cos\beta - \sin\alpha\sin\beta\).

The difference versions have the same shape with one sign turned. Sine's difference subtracts:
\(\sin(\alpha - \beta) = \sin\alpha\cos\beta - \cos\alpha\sin\beta\). Cosine's difference adds:
\(\cos(\alpha - \beta) = \cos\alpha\cos\beta + \sin\alpha\sin\beta\).

That flip is the part worth remembering. The sine keeps the sign of the sign in the angle, and the
cosine reverses it, which is why \(\cos(\alpha - \beta)\) is the one that expands with two plus
signs.

## Combining two triangles

Each term in the expansion is a ratio from one angle times a ratio from the other, so two right
triangles are enough to evaluate it. If \(\sin\alpha = 3/5\) and \(\cos\beta = 12/13\), the first
triangle has opposite 3 and hypotenuse 5, giving \(\cos\alpha = 4/5\), and the second has adjacent
12 and hypotenuse 13, giving \(\sin\beta = 5/13\).

Then \(\sin(\alpha + \beta) = 3/5 \cdot 12/13 + 4/5 \cdot 5/13 = 36/65 + 20/65 = 56/65\). With both
angles acute every ratio is positive, so no sign needs repairing and the answer is the fraction as
it comes.

## Theorem (Sum and difference formulas)

$\sin(\alpha \pm \beta) = \sin\alpha\cos\beta \pm \cos\alpha\sin\beta$ and $\cos(\alpha \pm \beta) = \cos\alpha\cos\beta \mp \sin\alpha\sin\beta$, with signs crossed, and $\tan(\alpha \pm \beta) = \frac{\tan\alpha \pm \tan\beta}{1 \mp \tan\alpha\tan\beta}$.

## Proof

Rotate the unit circle by $\beta$ and compare coordinates, or use the distance formula on the unit circle: the chord between the points at angles $\alpha$ and $\beta$ has length depending on $\alpha - \beta$, and expanding the squared distance gives the cosine formula. The sine formula follows from the cosine one using $\sin x = \cos(\pi/2 - x)$. The tangent formula is the quotient of the two.

## Worked example

Compute $\sin 75^\circ$ using $75^\circ = 45^\circ + 30^\circ$.

**Step 1.** $\sin 45^\circ\cos 30^\circ = (\sqrt2/2)(\sqrt3/2) = \sqrt6/4$.

**Step 2.** $\cos 45^\circ\sin 30^\circ = (\sqrt2/2)(1/2) = \sqrt2/4$.

**Step 3.** The sum is $(\sqrt6 + \sqrt2)/4 \approx 0.9659$.

**Answer.** $\sin 75^\circ = (\sqrt6 + \sqrt2)/4$.

**Check.** The value is just below $1$, as expected for an angle near $90^\circ$, and the exact form squares to $(8 + 4\sqrt3)/16 = (2+\sqrt3)/4$, consistent with $\sin^2 75^\circ = (1 + \cos 150^\circ)/2$.

### Counterexample

The signs in the cosine formula are crossed, and treating them as matching reverses the difference case. For $\cos(\alpha - \beta)$ the formula has a plus sign: $\cos 15^\circ = \cos(45^\circ - 30^\circ) = (\sqrt6 + \sqrt2)/4 \approx 0.966$, positive and large. Using the minus sign would give about $0.259$, which is $\sin 15^\circ$ instead.
