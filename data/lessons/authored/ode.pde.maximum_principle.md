# The parabolic maximum principle

A solution of the heat equation cannot exceed its initial and boundary values. The maximum principle converts that observation into a comparison tool and a short uniqueness proof.

## The interior maximum

At an interior maximum in space and time, the time derivative is non-negative and the second spatial derivative is non-positive. The heat equation sets them equal, so a non-constant solution cannot attain an interior maximum.

## Boundary data

The maximum is therefore attained on the parabolic boundary, which is the initial line together with the lateral boundary. The value there is read from the data rather than computed from the equation.

## Comparison principle

If two solutions are ordered on the parabolic boundary then they stay ordered inside. Applying that to a solution and to a constant gives uniqueness and an explicit bound on the solution.

To check your understanding, write the sign conditions at an interior maximum, identify the parabolic boundary and compare two ordered solutions.

The maximum principle is the parabolic analogue of an energy estimate, and it gives pointwise bounds that an energy method cannot.

## Theorem (maximum principle)

If $u$ is harmonic and continuous on the closure of a bounded region, then $u$ attains its maximum and minimum on the boundary. If $u$ attains an interior maximum, then $u$ is constant.

## Proof

Suppose $u$ has a strict interior maximum at $a$. On a small circle around $a$ the average is strictly less than $u(a)$, contradicting the mean value property. For a non-strict maximum apply the argument to $u(x)+\varepsilon|x|^2$, which is strictly subharmonic, and let $\varepsilon\to0$. The minimum follows by applying the result to $-u$.

## Worked example

Take $u(x,y)=x$ on the unit disc.

**Step 1.** $\Delta u=0$, so $u$ is harmonic.

**Step 2.** On the boundary $x=\cos\theta$, whose maximum is 1 at $(1,0)$ and minimum $-1$ at $(-1,0)$.

**Step 3.** The interior values lie strictly between them, so no interior extremum occurs.

**Answer.** $\max=1$ and $\min=-1$, both on the boundary.

**Check.** At the centre $u=0$, strictly between the extremes, consistent with the principle.

### Common mistake

Expecting the maximum principle for $u=x^2+y^2$, which is subharmonic with an interior minimum, or for a solution of a non-elliptic equation such as the wave equation.
