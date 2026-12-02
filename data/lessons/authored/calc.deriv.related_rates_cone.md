# Related rates: conical tank

Water in a cone relates volume, depth and radius. A fixed shape ratio reduces the volume formula to one variable.

## The shape ratio

If the surface radius is half the depth, then \(r=h/2\) at every water level. Similar triangles keep the ratio constant.

Substitute the ratio into the cone volume before differentiating. This avoids a second unknown rate.

The ratio is a property of the tank, so it does not change as the water rises.

## The volume relation

With \(r=h/2\), \(V=\pi h^3/12\). Differentiating gives \(dV/dt=(\pi h^2/4)\,dh/dt\).

The rate of depth change grows as the cone narrows. The same inflow produces a faster rise at a smaller depth.

The factor \(h^2\) makes the relation nonlinear, so the depth rate is not constant.

## Solving the rate

Substitute the current depth and the known inflow. Solve for \(dh/dt\).

Keep the factor of \(\pi\) consistent. If the inflow is given as a multiple of \(\pi\), the \(\pi\) cancels.

Check the units: volume per time divided by area gives length per time.

## Theorem (Rising water in a conical tank)

An inverted cone has height \(H\) and top radius \(R\). Water at depth \(h\) has surface radius \(r=Rh/H\), so the volume is
\[
V=\frac{\pi R^2}{3H^2}h^3.
\]
If water enters at rate \(Q=dV/dt\), then
\[
\frac{dh}{dt}=\frac{Q\,H^2}{\pi R^2 h^2}.
\]

## Proof

Similar triangles give \(r/h=R/H\), so \(r=Rh/H\). Substituting into \(V=\frac13\pi r^2h\) gives
\[
V=\frac{\pi R^2}{3H^2}h^3.
\]
Differentiating with respect to \(t\),
\[
\frac{dV}{dt}=\frac{\pi R^2}{H^2}h^2\frac{dh}{dt},
\]
and solving for \(dh/dt\) gives the formula.

## Worked example

A cone has \(H=10\) m and \(R=4\) m. Water enters at \(Q=3\ \text{m}^3/\text{min}\). When the depth is \(h=5\) m,
\[
\frac{dh}{dt}=\frac{3(100)}{\pi(16)(25)}=\frac{300}{400\pi}\approx0.2387\ \text{m/min}.
\]

**Answer.** \(\frac{dh}{dt}\approx0.2387\) m/min, about \(23.9\) cm per minute.

**Check.** At \(h=5\) the surface radius is \(2\) m and the surface area is \(4\pi\ \text{m}^2\). Dividing the inflow by the area gives \(3/(4\pi)\approx0.239\), the same rate.

### Common mistake

Treating the cone as a cylinder of constant radius \(R\) ignores the taper and underestimates the rate at low depths. A second error is to differentiate \(V=\frac13\pi r^2h\) while treating \(r\) as constant; both \(r\) and \(h\) depend on \(t\), though the similarity relation removes one of them.
