# Related rates: angle of elevation

An angle of elevation changes as an object moves. The tangent ratio connects the height and the horizontal distance.

## The tangent ratio

Tangent theta equals height divided by horizontal distance. The height is constant when the observer moves. The angle is a function of the distance.

## Differentiating

Differentiate both sides with respect to time. The derivative of tangent is secant squared. The angle rate is proportional to the distance rate divided by the squared distance.

## The angle rate

A small distance rate produces a larger angle rate when the observer is close. The rate decreases as the distance grows. The sign records whether the angle is increasing or decreasing.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (Rate of change of an angle of elevation)

A point at fixed height \(h\) moves horizontally with speed \(v\), and \(\theta\) is the angle of elevation from a fixed observer. Since \(\tan\theta=h/x\),
\[
\frac{d\theta}{dt}=-\frac{h}{x^2}\cos^2\theta\,\frac{dx}{dt},
\]
where \(x\) is the horizontal distance and \(\cos^2\theta=x^2/(x^2+h^2)\).

## Proof

Differentiate \(\tan\theta=h x^{-1}\) with respect to \(t\):
\[
\sec^2\theta\,\frac{d\theta}{dt}=-h x^{-2}\frac{dx}{dt}.
\]
Since \(\sec^2\theta=1/\cos^2\theta\), multiplying by \(\cos^2\theta\) gives the formula. From \(\tan\theta=h/x\) and \(\cos\theta=x/\sqrt{x^2+h^2}\), we get \(\cos^2\theta=x^2/(x^2+h^2)\).

## Worked example

A drone flies at a constant height of \(10\) m, directly away from an observer, at \(2\) m/s. When it is \(20\) m horizontally from the observer,
\[
\frac{d\theta}{dt}=-\frac{10}{400}\cdot\frac{400}{500}\cdot2=-0.04\ \text{rad/s}.
\]
The angle is shrinking at about \(0.04\) radians per second.

**Answer.** \(\frac{d\theta}{dt}=-0.04\) rad/s, that is about \(-2.29\) degrees per second.

**Check.** At \(x=20\) and \(h=10\), \(\tan\theta=0.5\) and \(\theta\approx0.4636\) rad. A step of \(0.1\) s changes \(x\) by \(0.2\) m and \(\theta\) by about \(-0.004\) rad, matching the rate.

### Common mistake

Forgetting the chain rule through \(\theta\) gives \(\sec^2\theta\) in the wrong place. Another error is to use \(\sin\theta=h/r\) with \(r\) constant: the distance to the drone grows, so \(r\) is not fixed. The sign must also match the geometry: a receding drone lowers the angle.
