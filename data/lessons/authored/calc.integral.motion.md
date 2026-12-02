# Motion problems with integrals

For a particle with position \(s(t)\), velocity is the derivative and displacement is the integral of velocity.

## Velocity and position

Velocity is \(s'(t)\). Position is an antiderivative of velocity, determined up to a constant.

For \(s(t)=t^2+bt\), velocity is \(2t+b\).

The constant of integration is fixed by an initial position.

## Displacement

Displacement over \([a,c]\) is \(s(c)-s(a)\), which also equals \(\int_a^c v(t)dt\).

Displacement is a signed quantity. It can be zero even when the particle moved.

Distance travelled is the integral of speed, which is different from displacement.

## Average velocity

Average velocity is displacement divided by elapsed time. It is not the average of the endpoint velocities in general.

For a linear velocity, the average over an interval equals the velocity at the midpoint.

Average speed uses distance, while average velocity uses displacement.

If velocity is linear, average velocity equals the velocity at the midpoint of the time interval. That midpoint rule is a useful check.

## Theorem (Displacement and distance from velocity)

For a particle with velocity \(v(t)\) on \([a,b]\), the displacement is \(\int_a^b v(t)\,dt\) and the total distance travelled is \(\int_a^b |v(t)|\,dt\).

## Proof

Let \(s(t)\) be position. The fundamental theorem gives \(s(b)-s(a)=\int_a^b s'(t)\,dt=\int_a^b v(t)\,dt\). Distance accumulates the speed \(|v|\), so it is the integral of \(|v|\); splitting at the zeros of \(v\) evaluates it.

## Worked example

A particle has \(v(t)=t^2-4\) on \([0,3]\). The displacement is
\[
\int_0^3 (t^2-4)\,dt = 9-12 = -3.
\]
The velocity vanishes at \(t=2\). On \([0,2]\), \(|v|=4-t^2\), with integral \(8-8/3=16/3\). On \([2,3]\), \(|v|=t^2-4\), with integral \((9-12)-(8/3-8)=7/3\). The distance is \(23/3 \approx 7.667\).

**Answer.** Displacement \(-3\), distance \(23/3\).

**Check.** The particle moves backward for \(t<2\) and forward after, so the distance exceeds the magnitude of the displacement: \(23/3 > 3\).

### Common mistake

Distance travelled is not the same as displacement. A common error is to integrate \(v\) and take the absolute value at the end, which discards the cancellation between the two directions.
