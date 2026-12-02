# Work by pumping a liquid

## Lifting a slice

Pumping a liquid means lifting each thin slice to the rim, so every slice has its own distance. A cubic metre of water weighs \(1000 \times 9.8 = 9800\) newtons. Lifting it 3 metres takes \(9800 \times 3 = 29400\) joules. Slices at different depths therefore do different amounts of work.

## The work integral

The work integral adds the slices: \(W = \int \rho g A(y)(h - y)\,dy\), where \(h - y\) is the lift. For a tank of constant area 2 square metres and water 4 metres deep with the rim at \(y = 0\), the integral gives \(9800 \cdot 2 \cdot 8 = 156800\) joules.

## A cylindrical tank

A cylindrical tank of radius 2 and height 5, full to the rim, needs \(W = 9800\pi(4)\int_0^5 y\,dy = 9800\pi \cdot 50 \approx 1,539,000\) joules. The empty tank gives zero work and a half-full tank gives one quarter, since both the depth and the lift halve.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Worked example

A hemispherical bowl of radius 3 metres is full of water and pumped over the rim. Find the work.

Measure height $y$ from the bottom. A slice at height $y$ is a disk of radius $\sqrt{9-y^2}$, so its area is $\pi(9-y^2)$ and its weight is $9800\pi(9-y^2)\,dy$ newtons. It must be lifted $3-y$ metres, so

$$W=9800\pi\int_0^3(9-y^2)(3-y)\,dy.$$

The integrand expands to $27-9y-3y^2+y^3$, whose integral is

$$81-\frac{81}{2}-27+\frac{81}{4}=\frac{135}{4}.$$

Therefore

$$W=9800\pi\cdot\frac{135}{4}=330750\pi\approx 1{,}039{,}083\ \text{joules}.$$

## Derivation

A thin slice of thickness $dy$ at height $y$ has volume $A(y)\,dy$ and weight $\rho g A(y)\,dy$. Lifting it to the rim requires that weight times the vertical distance $h-y$, so the work on the slice is

$$dW=\rho g A(y)(h-y)\,dy.$$

The total work is the sum over slices. Because the distance and the area are continuous functions of $y$, the Riemann sums converge to the integral

$$W=\rho g\int_0^h A(y)(h-y)\,dy.$$

The formula is the same whether the tank is emptied from the top or the liquid is lifted to a fixed outlet above the rim; only the distance factor changes.
