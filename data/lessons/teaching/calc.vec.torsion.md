# Torsion of a Space Curve

**Torsion:** For a regular space curve, the torsion is
$$ \tau = \frac{(r' \times r'') \cdot r'''}{\lVert r' \times r''\rVert^2}. $$
It measures how quickly the curve twists out of its osculating plane, and it is defined only where $r' \times r''$ is nonzero.

## How a curve leaves its osculating plane

At each point the first two derivatives span the osculating plane, and the binormal $B = (r' \times r'')/\lVert r' \times r''\rVert$ is normal to it. Torsion records how $B$ turns as the point moves. A planar curve has constant binormal, so its torsion is zero; a helix has constant nonzero torsion.

## Worked: the twisted cubic and the helix

1. For $r(t) = (t, t^2, t^3)$ at $t = 0$: $r' = (1,0,0)$, $r'' = (0,2,0)$, $r''' = (0,0,6)$.
2. Then $r' \times r'' = (0,0,2)$, its squared length is 4, and the dot product with $r'''$ is 12, so $\tau = 3$.
3. For the helix $r(t) = (\cos t, \sin t, t)$ at $t = 0$, the same computation gives $\tau = 1/2$.

## Torsion versus curvature

Curvature measures how fast the tangent turns and is always nonnegative; torsion measures how fast the curve leaves its plane and is signed. A circle has constant positive curvature and zero torsion, a helix has both constant, and a straight line has both zero. The pair $(\kappa, \tau)$ determines a space curve up to rigid motion, which is the fundamental theorem of space curves.

## Theorem (torsion)

For a curve with $r' \times r'' \neq 0$,
$$\tau = \frac{(r' \times r'') \cdot r^{(3)}}{|r' \times r''|^{2}}.$$
Torsion measures how fast the osculating plane turns, and a curve lies in a plane exactly when $\tau \equiv 0$.

## Proof

Let $B = T \times N$ be the unit binormal, so $B$ is normal to the osculating plane. Then $dB/ds = -\tau N$ defines $\tau$, and $\tau = -B' \cdot N$. Now $B = (r' \times r'')/|r' \times r''|$ and differentiating along $t$ gives a numerator $(r^{(3)} \cdot (r' \times r''))/|r' \times r''|$ after the terms containing $r'' \times r''$ vanish; converting $d/ds$ to $d/dt$ by dividing by $|r'|$ and collecting factors yields the stated formula. If the curve is planar, $r'$, $r''$, $r^{(3)}$ are linearly dependent, the triple product vanishes and $\tau = 0$; conversely $\tau = 0$ makes $B$ constant, so the curve stays in a plane perpendicular to $B$.

## Worked example

Compute the torsion of the helix $r(t) = (\cos t,\ \sin t,\ t)$.

**Step 1.** $r' = (-\sin t,\ \cos t,\ 1)$, $r'' = (-\cos t,\ -\sin t,\ 0)$, $r^{(3)} = (\sin t,\ -\cos t,\ 0)$.

**Step 2.**
$$r' \times r'' = \begin{vmatrix} i & j & k \\ -\sin t & \cos t & 1 \\ -\cos t & -\sin t & 0\end{vmatrix} = (\sin t,\ -\cos t,\ \sin^2 t + \cos^2 t) = (\sin t,\ -\cos t,\ 1).$$

**Step 3.** $|r' \times r''|^2 = \sin^2 t + \cos^2 t + 1 = 2$.

**Step 4.** $(r' \times r'') \cdot r^{(3)} = \sin^2 t + \cos^2 t + 0 = 1$, so $\tau = 1/2$.

**Answer.** $\tau = \tfrac12$, constant.

**Check.** A helix of radius $a$ and pitch parameter $b$ has $\tau = b/(a^2 + b^2)$; here $a = b = 1$, giving $1/2$. For $b = 0$ the curve is a circle, the formula gives $0$ and the curve is planar, as it must be.

### Common mistake

Reporting the torsion of a planar curve as nonzero after a sign slip in the triple product, or forgetting to divide by $|r' \times r''|^2$ (not by $|r'|$). Both errors survive a sanity check on a circle, because a circle's torsion is zero either way — test on a helix instead.
