# Angular Velocity and Linear Speed

**Angular velocity:** the rate at which an angle turns, measured in degrees or radians per unit time; multiplying it by the radius gives the linear speed along the circle.

## Two rates for one motion

A point moving around a circle has two speeds worth distinguishing. The angular velocity says how fast the central angle sweeps, measured as an angle per unit time. The linear speed says how fast the point itself travels along the arc, measured as a distance per unit time. One full revolution is 360 degrees, or two pi radians, and the arc covered in that revolution is the circumference, so the two rates differ by the radius.

## Converting between them

If a wheel makes a whole number of revolutions in a given number of seconds, its angular velocity in degrees per second is 360 times the number of revolutions divided by the seconds. Multiplying that by the radius gives the linear speed of a point on the rim. In radians the arithmetic is cleaner, because one revolution is two pi radians and the arc length is the radius times the angle, so the linear speed is simply the radius times the angular velocity with no conversion factor.

## Why the distinction matters

The distinction explains why two points on the same rotating disc have the same angular velocity but different linear speeds: the outer point covers more arc in the same time. It is the reason a gear train changes speed at each mesh, since the teeth move at one linear speed while the angular velocities differ with the radii. Problems about wheels, pulleys, belts and satellites are all the same computation, differing only in which of the two rates is given.

## Theorem (Angular velocity)

For an object moving on a circle of radius $r$ with constant angular velocity $\omega$ radians per second, the linear speed is $v = r\omega$, the angle after time $t$ is $\theta = \omega t$, and the period is $T = 2\pi/\omega$.

## Proof

The arc travelled in time $t$ is $r\omega t$, so the speed is its derivative $r\omega$. The angle is the integral of the constant angular velocity. One full revolution covers $2\pi$, so the time to complete it is $2\pi/\omega$.

## Worked example

A wheel of radius $0.3$ m spins at $600$ revolutions per minute. Find the linear speed of a point on its rim.

**Step 1.** $\omega = 600\cdot2\pi/60 = 20\pi$ rad/s.

**Step 2.** $v = r\omega = 0.3\cdot20\pi = 6\pi$ m/s.

**Step 3.** That is about $18.85$ m/s.

**Answer.** The rim speed is $6\pi \approx 18.85$ m/s.

**Check.** The circumference is $0.6\pi$ m and the wheel turns $10$ times per second, giving $6\pi$ m/s, consistent.

### Counterexample

Angular velocity alone does not determine linear speed, which is why radius must appear. Two wheels spinning at the same $\omega$ have rim speeds in the ratio of their radii, so a small gear and a large gear on the same shaft move their teeth at different speeds. Applying $v = \omega$ without the radius is dimensionally inconsistent.
