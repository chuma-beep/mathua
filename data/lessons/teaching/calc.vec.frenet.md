# The Frenet Frame

**Frenet frame:** At a point of a regular space curve, the unit tangent $T = r'/\lVert r'\rVert$, the unit normal $N = T'/\lVert T'\rVert$, and the unit binormal $B = T \times N$ form an orthonormal frame $(T, N, B)$. The binormal can also be computed as $B = (r' \times r'')/\lVert r' \times r''\rVert$.

## Three perpendicular unit vectors

$T$ points along the motion, $N$ points toward the centre of curvature, and $B$ completes the right-handed triple. The frame changes along the curve, and the Frenet-Serret equations describe that change using curvature and torsion. The order of the triple matters: swapping two vectors changes the sign of the cross product.

## Worked: the frame of a circle

1. For $r(t) = (\cos t, \sin t, 0)$, $r' = (-\sin t, \cos t, 0)$ and $\lVert r'\rVert = 1$.
2. $T = (-\sin t, \cos t, 0)$; $T' = (-\cos t, -\sin t, 0)$, so $N = (-\cos t, -\sin t, 0)$.
3. $B = T \times N = (0, 0, 1)$, and the torsion is zero because the circle is planar.

At $t = 0$ this gives $T = (0,1,0)$, $N = (-1,0,0)$ and $B = (0,0,1)$.

## Why the binormal matters

$B$ is the normal to the osculating plane, so it is the vector the torsion turns. The generated questions ask for the whole frame, $T$, $N$ then $B$, entered as the nine components $(T_x, T_y, T_z, N_x, N_y, N_z, B_x, B_y, B_z)$ and $B$ is defined only where $r' \times r''$ is nonzero. When the curve is planar, $B$ is constant; when it twists, $B$ moves and the torsion measures the rate.

## Theorem (the Frenet frame)

For a curve with nonzero curvature,
$$T = \frac{r'}{|r'|}, \qquad N = \frac{T'}{|T'|}, \qquad B = T \times N,$$
and the frame $\{T, N, B\}$ is orthonormal and right-handed. The Frenet–Serret equations are
$$T' = \kappa |r'|\,N, \qquad N' = -\kappa |r'|\,T + \tau |r'|\,B, \qquad B' = -\tau |r'|\,N.$$

## Proof

$T$ is a unit vector by construction and $T \cdot T' = 0$ shows $N \perp T$; $B$ is a unit vector perpendicular to both, and $T, N, B$ form a right-handed triple because $B = T \times N$. Expanding $T'$ in this basis, only the $N$ component survives, and its magnitude is $|T'| = \kappa |r'|$. For $N'$, differentiate $N \cdot T = 0$ and $N \cdot N = 1$ to see that $N'$ has no $N$ component, and its $T$ and $B$ components are fixed by differentiating $N \cdot T$ and $N \cdot B$, giving the stated coefficients with $\tau$ defined by $B' = -\tau |r'| N$.

## Worked example

Build the Frenet frame of the helix $r(t) = (\cos t, \sin t, t)$ at $t = 0$.

**Step 1.** $r'(0) = (0, 1, 1)$, $|r'| = \sqrt2$, so $T = (0,\ 1/\sqrt2,\ 1/\sqrt2)$.

**Step 2.** $T(t) = (-\sin t,\ \cos t,\ 1)/\sqrt2$, hence $T'(0) = (-1,\ 0,\ 0)/\sqrt2$ and $|T'| = 1/\sqrt2$, giving $N = (-1,\ 0,\ 0)$.

**Step 3.** $B = T \times N = \left(0,\ -1/\sqrt2,\ 1/\sqrt2\right)$.

**Step 4.** Check the frame: $T \cdot N = 0$, $T \cdot B = -1/2 + 1/2 = 0$, $N \cdot B = 0$, and each vector has length $1$.

**Answer.** $T = (0, 1, 1)/\sqrt2$, $N = (-1,0,0)$, $B = (0,-1,1)/\sqrt2$.

**Check.** $\kappa = |T'|/|r'| = (1/\sqrt2)/\sqrt2 = 1/2$, which matches the circle of radius $1$ the helix projects onto; $\tau = 1/2$ as computed separately, and the two values agree because this helix has $a = b = 1$.

### Common mistake

Normalising $r''$ and calling it $N$. The principal normal is the normalised derivative of the unit tangent, and for a curve with changing speed the two differ; for the helix, $r''(0) = (-1,0,0)$ happens to point the same way, which hides the error until a curve with non-constant speed is tried.
