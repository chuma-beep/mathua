# Related rates: sliding ladder

A sliding ladder links the horizontal and vertical distances through the Pythagorean theorem. Differentiating that relation connects the rates.

## The geometric relation

For a ladder of length \(L\), \(x^2+y^2=L^2\). The length is constant, so its derivative is zero.

Differentiating gives \(2x\,dx/dt+2y\,dy/dt=0\).

The relation holds at every instant, which is why differentiating it produces a relation between the rates.

## Solving for a rate

Substitute the current position and the known rate. Solve for the unknown rate.

Choose a Pythagorean triple so the arithmetic is exact. The signs tell whether a distance is increasing or decreasing.

A rate is instantaneous, so use the position at that instant, not an average position.

## Direction and speed

As the top descends, the base moves away from the wall. The speeds are related by the ratio of the two distances.

A common error is to forget that the top’s rate is negative when it moves downward.

The base moves faster when the ladder is nearly vertical, because the ratio \(y/x\) is large.

## Theorem (A sliding ladder)

A ladder of length \(L\) leans against a vertical wall. If \(x\) is the distance from the wall to the foot and \(y\) is the height of the top, then
\[
x^2+y^2=L^2,\qquad x\frac{dx}{dt}+y\frac{dy}{dt}=0.
\]
Hence \(\frac{dy}{dt}=-\frac{x}{y}\frac{dx}{dt}\).

## Proof

Differentiate \(x^2+y^2=L^2\) with respect to \(t\), using the chain rule and the fact that \(L\) is constant:
\[
2x\frac{dx}{dt}+2y\frac{dy}{dt}=0.
\]
Divide by \(2y\), which is nonzero while the ladder touches the wall above the ground, to obtain the formula.

## Worked example

A \(5\) m ladder has its foot \(3\) m from the wall and is pulled away at \(1\) m/s. Then \(y=\sqrt{25-9}=4\) m and
\[
\frac{dy}{dt}=-\frac{3}{4}(1)=-0.75\ \text{m/s}.
\]
The top descends at \(0.75\) m/s.

**Answer.** \(\frac{dy}{dt}=-0.75\) m/s.

**Check.** After \(0.1\) s the foot is at \(3.1\) m and the top at \(\sqrt{25-9.61}\approx3.923\) m, a drop of about \(0.077\) m, which matches \(0.75\cdot0.1\).

### Common mistake

The speed of the top is not the same as the speed of the foot. The ratio \(x/y\) converts one into the other and changes as the ladder slides. A second error is to treat \(L\) as varying; the ladder is rigid.
