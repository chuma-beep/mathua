# Centroid of a curve

The centroid of a curve is its balance point. It is a pair of averages weighted by arc length, so the answer depends on the geometry of the curve and not only on its endpoints.

## The x-coordinate

For a curve \(y=f(x)\) from \(x=a\) to \(x=b\), the arc length element is
\[
ds=\sqrt{1+(f'(x))^2}\,dx.
\]
The centroid coordinates are
\[
\bar x=\frac{1}{L}\int_a^b x\,ds,\qquad \bar y=\frac{1}{L}\int_a^b f(x)\,ds,
\]
where \(L\) is the arc length.

Each coordinate is an average over the curve. The denominator \(L\) is the total weight, and the numerator adds up the coordinate times the weight.

For a straight segment the arc length element is constant up to a factor. The factor cancels in the average, so the centroid is the midpoint of the endpoints.

## The y-coordinate

The \(y\)-coordinate uses the same weighted average with \(f(x)\) in place of \(x\). For a straight segment from \((x_1,y_1)\) to \((x_2,y_2)\),
\[
\bar y=\frac{y_1+y_2}{2}.
\]
The result does not depend on the slope, because the length weighting is uniform along a straight line.

For a curved graph the average is no longer the midpoint. A curve that spends more of its length near one end pulls the centroid toward that end.

## Arc length

The weight in both averages is the arc length. For a straight segment the length is the distance between the endpoints:
\[
L=\sqrt{(x_2-x_1)^2+(y_2-y_1)^2}.
\]
When the displacement is a Pythagorean triple, the length is an integer and the centroid coordinates stay rational.

Computing the length first is the usual order of work. The centroid is then one integral away, and for a straight segment the integral is just the average of the endpoint coordinates.

## Worked example

Find the centroid of the quarter circle $x=2\cos t$, $y=2\sin t$ for $0\le t\le \pi/2$.

The speed is $\sqrt{(-2\sin t)^2+(2\cos t)^2}=2$, so $ds=2\,dt$ and the length is

$$L=\int_0^{\pi/2}2\,dt=\pi.$$

The first moments are

$$\int x\,ds=\int_0^{\pi/2}4\cos t\,dt=4,\qquad \int y\,ds=\int_0^{\pi/2}4\sin t\,dt=4.$$

Therefore

$$\bar x=\bar y=\frac{4}{\pi}\approx 1.273.$$

The centroid lies on the bisector at distance $4/\pi$ from each axis, which is less than the midpoint $1.414$ of the chord. The arc spends more of its length near the far point $(2,0)$ and $(0,2)$ than near the chord, so the balance point moves outward.

## Derivation

A curve is split into $n$ pieces of length $\Delta s_i$, each with a sample point $(x_i,y_i)$. The balance point of the discrete set of weights is

$$\bar x=\frac{\sum x_i\,\Delta s_i}{\sum \Delta s_i},\qquad \bar y=\frac{\sum y_i\,\Delta s_i}{\sum \Delta s_i}.$$

As the partition is refined and the curve is rectifiable, both sums converge to integrals against arc length, and the denominator converges to $L$. Hence

$$\bar x=\frac{1}{L}\int_C x\,ds,\qquad \bar y=\frac{1}{L}\int_C y\,ds.$$

For a graph $y=f(x)$ the element is $ds=\sqrt{1+f'(x)^2}\,dx$, which recovers the formulas in the lesson. For a straight segment the parameterisation is affine, the weight $ds$ is constant in the parameter, and the average of a linear coordinate is the average of its endpoint values.
