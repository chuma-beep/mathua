# Hydrostatic Force

**Hydrostatic force:** The force on a vertical plate is $F = \rho g \int y\, w(y)\, dy$, where $y$ is the depth below the surface, $w(y)$ the plate's width at that depth, and $\rho g$ the weight density of the fluid. Pressure grows linearly with depth, so the force is a first moment of the width.

## Pressure grows with depth

At depth $y$ the pressure is $\rho g y$. A thin horizontal strip of height $dy$ and width $w(y)$ has area $w(y)\,dy$, so the force on it is $\rho g\, y\, w(y)\, dy$. Adding the strips turns the force into the integral above.

## Worked: a rectangular plate

1. A plate 2 metres wide has its top at depth 0 and bottom at depth 3, with $\rho g = 10$.
2. The force is $10 \cdot 2 \int_0^3 y\,dy = 10 \cdot 2 \cdot 9/2 = 90$.
3. If a 2-metre plate sits between depths 1 and 3, the force is $10 \cdot 2\,(9 - 1)/2 = 80$.

## Why the integral appears

The pressure is not constant over the plate, so multiplying the total area by one pressure would be wrong. The integral weights each strip by its depth, which is why a deeper plate feels more force even when its area is unchanged. The same formula with a variable width handles triangles, semicircles and any other vertical shape.

## Derivation

At depth $h$ below the surface a fluid exerts pressure $p=\rho g h$ in every direction. Consider a horizontal strip of a vertical plate at depth $h$, of height $dh$ and width $w(h)$. Its area is $w(h)\,dh$, so the force on it is

$$dF=p\,dA=\rho g h\,w(h)\,dh.$$

The total force is the sum over strips, and because pressure and width are continuous functions of depth, the Riemann sums converge to

$$F=\rho g\int_0^H h\,w(h)\,dh.$$

The depth is measured from the free surface, not from the bottom of the plate, and that choice fixes the coordinate in the integral. If the plate is described by $x$ running along its width and $y$ vertically, then $h$ is a linear function of $y$ and $w$ is the horizontal extent at that height. The same argument gives the hydrostatic moment about an axis by weighting each strip with its depth or its horizontal position, which is how the centre of pressure is computed.
