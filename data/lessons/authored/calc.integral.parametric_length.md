# Arc length of parametric curves

## The speed of a parametrisation

A parametrisation \(x(t), y(t)\) moves along a curve with speed \(\sqrt{x'(t)^2 + y'(t)^2}\). For \(x = t^2\) and \(y = t^3\) the derivatives at \(t = 1\) are 2 and 3, so the speed there is \(\sqrt{13} \approx 3.606\). Speed is a rate per unit of the parameter.

## The length integral

The length is the integral of speed: \(L = \int_a^b \sqrt{x'^2 + y'^2}\,dt\). A circle of radius 3 has \(x = 3\cos t\) and \(y = 3\sin t\), with speed 3 and length \(6\pi \approx 18.85\) over one turn. The result matches the circumference formula.

## A straight segment

A straight segment is the check case. With \(x = 2t\) and \(y = 3t + 1\) on the interval from 0 to 1 the speed is constant at \(\sqrt{13}\), so the length is 3.606. The endpoints are \((0,1)\) and \((2,4)\). Their distance is \(\sqrt{4+9} = \sqrt{13}\), so both methods agree.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Worked example

Find the length of one arch of the cycloid $x=t-\sin t$, $y=1-\cos t$ for $0\le t\le 2\pi$.

The derivatives are $x'=1-\cos t$ and $y'=\sin t$, so

$$(x')^2+(y')^2=(1-\cos t)^2+\sin^2t=2-2\cos t=4\sin^2\frac{t}{2}.$$

On the interval the sine is nonnegative, so the speed is $2\sin(t/2)$ and

$$L=\int_0^{2\pi}2\sin\frac{t}{2}\,dt=\left[-4\cos\frac{t}{2}\right]_0^{2\pi}=4+4=8.$$

The arch is 8 units long, and the generating circle has diameter 2, so the length is four diameters.

## Derivation

Partition the parameter interval at $a=t_0<t_1<\dots<t_n=b$. On the $i$-th subinterval the mean value theorem gives $\Delta x_i=x'(\xi_i)\Delta t_i$ and $\Delta y_i=y'(\eta_i)\Delta t_i$ for points $\xi_i,\eta_i$ in that subinterval. Hence the chord length is

$$\sqrt{(\Delta x_i)^2+(\Delta y_i)^2}=\sqrt{x'(\xi_i)^2+y'(\eta_i)^2}\,\Delta t_i.$$

As the mesh shrinks, both $\xi_i$ and $\eta_i$ approach the same point and the square root approaches the speed there, uniformly because the derivatives are continuous on a closed interval. The chord sums therefore converge to the integral of speed, and for a rectifiable curve the limit is independent of the partition. The same argument applies in three dimensions, where the speed is $\sqrt{x'^2+y'^2+z'^2}$.
