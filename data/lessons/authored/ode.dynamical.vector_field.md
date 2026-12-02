# Vector fields and flows

An autonomous system is a vector field, and its solutions are the curves that follow the field. The flow map collects the position at time t into a single map.

## The field

The right-hand side assigns a velocity to every point of the phase space. A solution is a curve whose tangent at each point equals that velocity, so the field is drawn as a set of arrows.

## The flow

The flow maps an initial point to its position after time t. It satisfies the group property that waiting s then t equals waiting s plus t, and it exists for all time when the field grows at most linearly.

## Orbits

The orbit is the image of one trajectory, with the time parameter forgotten. Distinct orbits cannot cross, because a crossing point would have two different velocities unless the field vanishes there.

To check your understanding, read the velocity at a point, write the flow map and trace one trajectory.

The flow is the object that turns a differential equation into a dynamical system, and every later concept is a property of that map.

## Theorem (the flow of a smooth vector field)

For a $C^1$ field $F$ on an open set, the map $(t,x_0)\mapsto x(t;x_0)$ is defined on an open set and satisfies $x(t+s;x_0)=x(t;x(s;x_0))$ wherever both sides exist, so the solutions form a local one-parameter group.

## Proof

Uniqueness from Lipschitz continuity gives that the solution starting at $x(s;x_0)$ agrees with the solution starting at $x_0$ shifted by $s$; both satisfy the same initial value problem at time $s$, so they coincide on the overlap. Differentiability in $x_0$ follows from the variational equation. The domain is open because the maximal interval depends continuously on the data.

## Worked example

For $F(x,y)=(-y,x)$ the orbits are circles.

**Step 1.** $x(t)=x_0\cos t-y_0\sin t$, $y(t)=x_0\sin t+y_0\cos t$.

**Step 2.** Then $x(t+s;x_0)=R_{t+s}x_0=R_tR_sx_0$, the group law with $R_\theta$ a rotation.

**Answer.** The flow of a linear centre is the rotation group.

**Check.** $\frac{d}{dt}R_tx_0=(-y,x)=F$ at $t=0$ and $R_{2\pi}=I$.

### Common mistake

Treating the flow as defined for all time. For $F=x^2$ the solution $x_0/(1-tx_0)$ blows up at $t=1/x_0$; the flow is only local.
