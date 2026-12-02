# Addition formulas for hyperbolic functions

Hyperbolic functions obey addition formulas like the circular ones, except that the sign of a product term is reversed.

## The double-angle formulas

Setting the two arguments equal collapses each addition formula. Thus
\(\sinh 2u = 2\sinh u\cosh u\) and \(\cosh 2u = \cosh^{2}u + \sinh^{2}u\). At \(u = 1\), with
\(\sinh 1 \approx 1.1752\) and \(\cosh 1 \approx 1.5431\), the first gives
\(2(1.1752)(1.5431) \approx 3.6269\), which is \(\sinh 2\). The second gives
\(2(1.5431)^{2} - 1 \approx 3.7622\), which is \(\cosh 2\). Both come out positive, unlike the
circular double angle, which can change sign.

## Adding two hyperbolic angles

The general formulas are \(\sinh(u+v) = \sinh u\cosh v + \cosh u\sinh v\) and
\(\cosh(u+v) = \cosh u\cosh v + \sinh u\sinh v\). With \(u = 1\) and \(v = 2\) the first reads
\(1.1752(3.7622) + 1.5431(3.6269) \approx 10.018\), which is \(\sinh 3\). The plus sign inside the
cosine formula is the difference from the circular case, where a minus appears. That sign is the
whole difference between the two families of formulas.

## Products of sinh and cosh

Read backwards, the addition formulas turn products into sums. The identity
\(2\sinh u\sinh v = \cosh(u+v) - \cosh(u-v)\) gives, at \(u = 2\) and \(v = 1\),
\(10.0677 - 1.5431 \approx 8.5246\), matching \(2(3.6269)(1.1752)\). The companion identity
\(2\cosh u\cosh v = \cosh(u+v) + \cosh(u-v)\) gives \(10.0677 + 1.5431 \approx 11.611\).

The formulas are worth memorising in pairs, since each has a companion. Check any hyperbolic
identity against the circular one and watch the signs.

## Theorem (Addition formulas and the Gudermannian link)

The hyperbolic addition formulas preserve the plus sign in both numerator combinations, and the Gudermannian satisfies $\tan(\operatorname{gd} x) = \sinh x$ and $\sinh(\operatorname{gd}^{-1}\theta) = \tan\theta$.

## Proof

Expand the exponentials as in the circular case, with the absence of an imaginary unit removing the alternating signs. For the Gudermannian, the circle and hyperbola are linked by the substitution $\theta = \operatorname{gd} x$, under which $\sin\theta = \tanh x$ and $\cos\theta = \operatorname{sech} x$; differentiating these relations gives the stated correspondence between the two geometries.

## Worked example

Verify $\tanh(x+y)$ with $x$ and $y$ chosen from a $3$-$4$-$5$ hyperbolic triple.

**Step 1.** Take $\sinh x = 3/4$, $\cosh x = 5/4$.

**Step 2.** Then $\tanh x = 3/5$.

**Step 3.** For $y = x$ the double-angle form gives $\tanh 2x = \frac{2\cdot3/5}{1 + 9/25} = \frac{6/5}{34/25} = \frac{15}{17}$.

**Answer.** $\tanh 2x = 15/17 \approx 0.882$.

**Check.** $\tanh 2x < 1$ as required, and the value is close to the asymptote, consistent with the angle being large.

### Counterexample

The circular double-angle formula for tangent has a minus in the denominator, while the hyperbolic one has a plus. Using the circular sign for the hyperbolic case gives $\frac{6/5}{1 - 9/25} = \frac{6/5}{16/25} = 1.875$, which exceeds the range $(-1,1)$ and is therefore impossible. The sign in the denominator enforces the range.
