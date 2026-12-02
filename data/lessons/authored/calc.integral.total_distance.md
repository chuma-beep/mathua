# Total distance from velocity

Distance travelled is the integral of speed, not velocity. A sign change in velocity splits the motion into separate pieces.

## Sign and direction

Velocity is positive when the particle moves forward and negative when it moves backward. Speed is \(|v(t)|\).

A zero of velocity is a turning point. The particle stops instantaneously and reverses direction.

Displacement uses velocity, while distance uses speed.

## Splitting the integral

Integrate the absolute value of velocity. Equivalently, split the interval at each zero and integrate the velocity with the correct sign.

Integrating velocity without splitting gives displacement, which can be smaller than the distance travelled.

A particle that moves forward and back can have zero displacement and positive distance.

## Computing the total

For \(v(t)=t-a\) on \([0,b]\), the distance is the sum of the two areas. The first piece is \(a^2/2\) and the second is \((b-a)^2/2\).

The total distance is never negative. A negative result signals a sign error in one of the pieces.

A sketch of velocity against time makes the two triangular areas visible.

## Theorem (Total distance as total variation)

If \(v\) is continuous on \([a,b]\), the total distance travelled by a particle with velocity \(v\) is \(\int_a^b |v(t)|\,dt\). On each interval where \(v\) keeps one sign this equals the absolute value of the displacement over that interval, and the total is the sum over the sign intervals. Always \(\left|\int_a^b v\right|\le\int_a^b|v|\), with equality exactly when \(v\) does not change sign.

## Proof

For a partition of \([a,b]\), the distance is at least the sum of the absolute displacements of the pieces, by the triangle inequality, and at most the sum of the integrals of \(|v|\) on the pieces. Refining the partition and using continuity makes both bounds converge to \(\int|v|\). Splitting at the zeros of \(v\) attains the bound piece by piece.

## Worked example

A particle has \(v(t)=3(t-1)(t-3)\) on \([0,4]\). Its displacement is
\[
\int_0^4 (3t^2-12t+9)\,dt=\left[t^3-6t^2+9t\right]_0^4=64-96+36=4.
\]
The velocity vanishes at \(1\) and \(3\). The displacements on \([0,1]\), \([1,3]\) and \([3,4]\) are \(4\), \(-4\) and \(4\), so the distances are \(4,4,4\). The total distance is \(12\).

**Answer.** Displacement \(4\), total distance \(12\).

**Check.** The antiderivative values at \(0,1,3,4\) are \(0,4,0,4\), so the successive changes are \(4,-4,4\); the absolute changes sum to \(12\).

### Common mistake

The odometer distance is not the net displacement. A common error is to report \(4\), which cancels the backward motion on \([1,3]\). Integrating \(|v|\) requires splitting at every zero of \(v\); taking the absolute value only at the end loses the sign changes.
