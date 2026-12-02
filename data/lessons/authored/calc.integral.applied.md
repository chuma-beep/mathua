# Applications of the Definite Integral

## Work by a variable force

When a force \(F(x)\) acts along the \(x\)-axis from \(x = a\) to \(x = b\), the work done is

\[W = \int_{a}^{b} F(x)\,dx\]

For a constant force this reduces to \(W = F\cdot d\). A spring with Hooke's-law force \(F(x) = kx\) stretched from 0 to \(L\) stores work \(W = kL^{2}/2\).

### Example

\(F(x) = 2x\) from 0 to 3: \(W = \int_{0}^{3} 2x\,dx = 9\) joules.

## Center of mass

A thin rod on \([a,b]\) with density \(\rho(x)\) has total mass \(M = \int_{a}^{b}\rho(x)\,dx\) and center of mass

\[\bar{x} = \frac{1}{M}\int_{a}^{b} x\,\rho(x)\,dx\]

For uniform density the center is the midpoint. Denser regions pull \(\bar{x}\) toward themselves: for \(\rho(x) = x\) on \([0,1]\), \(M = 1/2\) and \(\bar{x} = 2/3\).

## Surface of revolution

Revolving \(y = f(x) \geq 0\) about the \(x\)-axis sweeps bands of radius \(f(x)\) and slant width \(\sqrt{1+(f')^{2}}\,dx\):

\[S = 2\pi\int_{a}^{b} f(x)\sqrt{1+(f'(x))^{2}}\,dx\]

The \(2\pi f(x)\) factor is the circumference; the square root corrects for slant. Revolving a semicircle of radius \(r\) recovers \(S = 4\pi r^{2}\).

## Derivation

### Centre of mass

For point masses $m_i$ at positions $x_i$ on a line, the balance point is the weighted average

$$\bar x=\frac{\sum m_ix_i}{\sum m_i}.$$

For a rod with density $\rho(x)$, split it into pieces of mass $dm=\rho(x)dx$ at position $x$. The sums become integrals:

$$\bar x=\frac{\int_a^b x\rho(x)\,dx}{\int_a^b\rho(x)\,dx}=\frac{1}{M}\int_a^b x\,dm.$$

In the plane the same argument is applied to each coordinate separately, with $dm=\rho(x,y)\,dA$. The centre of mass is the point where a single force equal to the total weight would produce the same torque about every axis, which is exactly the statement that the first moments match.

### Work

For a constant force $F$ acting through a displacement $d$, the work is $Fd$. For a force that varies with position, split the path into short pieces of length $dx$ on which the force is nearly constant. The work on one piece is $F(x)dx$, and the total is the limit of the sum:

$$W=\int_a^bF(x)\,dx.$$

If the force is given as a function of the coordinate $y$ and the displacement is vertical, the same formula holds with $y$ as the variable. Pumping problems apply it with $F$ equal to the weight of a thin slice and $dx$ equal to the distance that slice is lifted.
