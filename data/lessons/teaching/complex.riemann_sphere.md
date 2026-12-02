# Riemann Sphere and Stereographic Projection

**Riemann sphere:** The one-point compactification $\hat{\mathbb C}=\mathbb C \cup \{\infty\}$ is the sphere $S^2$ via stereographic projection from the north pole: $(X,Y,Z)$ maps to $z=(X+iY)/(1-Z)$, and the north pole itself is $\infty$.

## Worked: one over z swaps zero and infinity

Track $w=1/z$ on the sphere:
1. As $z$ approaches 0, $|w|=1/|z|$ blows up, so $w$ tends to the north pole $\infty$.
2. As $|z|$ grows without bound, $|w|$ tends to 0, the south pole.
3. Read the swap: 0 and $\infty$ exchange places, a rotation of the sphere.

So $\infty$ is an ordinary point of the sphere: behavior there is studied in the chart $w=1/z$, where it becomes behavior at 0.

## Worked: the unit circle lifts to the equator

Lift $|z|=1$ through stereographic projection:
1. Points with $|z|=1$ satisfy $X^2+Y^2=(1-Z)^2$ on the sphere.
2. Combined with $X^2+Y^2+Z^2=1$ this forces $Z=0$.
3. Read the image: the equator $Z=0$, a circle on the sphere.

So stereographic projection sends circles on the sphere to circles or lines in the plane: the equator gives a circle, while any circle through the north pole gives a line.

## Worked: z squared has a double pole at infinity

Study $f(z)=z^2$ at $\infty$ via $w=1/z$:
1. Substitute: $g(w)=f(1/w)=w^{-2}$.
2. Read the singularity: a pole of order 2 at $w=0$.
3. Conclude $z^2$ has a double pole at $\infty$ on the sphere.

So meromorphic functions on the sphere are exactly rational functions: poles of finite order everywhere including $\infty$ leave only quotients of polynomials.

## Theorem (the Riemann sphere)

The one-point compactification $\hat{\mathbb{C}} = \mathbb{C}\cup\{\infty\}$ is homeomorphic to $S^2$ via stereographic projection $\sigma(z) = \left(\frac{2x}{1+|z|^2}, \frac{2y}{1+|z|^2}, \frac{|z|^2-1}{1+|z|^2}\right)$ for $z = x+iy$ and $\sigma(\infty) = (0,0,1)$. Under $\sigma$ the map $z \mapsto 1/z$ extends to a homeomorphism of $\hat{\mathbb{C}}$ exchanging $0$ and $\infty$.

## Proof

For $z \in \mathbb{C}$ one computes $|\sigma(z)|^2 = \frac{4|z|^2 + (|z|^2-1)^2}{(1+|z|^2)^2} = 1$, so the image lies on the sphere, and $\sigma$ is injective with inverse $z = \frac{X+iY}{1-Z}$ for $Z \ne 1$. As $|z| \to \infty$ the image tends to $(0,0,1)$, so $\sigma$ extends continuously to the compactification, and a continuous bijection from a compact space to a Hausdorff space is a homeomorphism. The inversion $z\mapsto1/z$ becomes $(X,Y,Z)\mapsto(X,-Y,-Z)$ in these coordinates up to the reflection $(X,Y)\mapsto(X,-Y)$, which is continuous on the sphere and swaps the poles.

## Worked example

Map $z = 1$, $z = i$ and $z = \infty$ to the sphere and check the inversion.

**Step 1.** $z=1$: $|z|^2 = 1$, so $\sigma(1) = (2/2, 0, 0) = (1,0,0)$, the equator point with longitude $0$.

**Step 2.** $z=i$: $\sigma(i) = (0, 2/2, 0) = (0,1,0)$, the equatorial point $90^\circ$ along.

**Step 3.** $z=\infty$ maps to $(0,0,1)$, the north pole, and $z=0$ to $(0,0,-1)$. Inversion sends $1 \mapsto 1$ (fixed), $i \mapsto -i$ and $0 \leftrightarrow \infty$.

**Answer.** $(1,0,0)$, $(0,1,0)$ and $(0,0,1)$ respectively.

**Check.** For $z=1$, $\sigma$ has norm $\sqrt{1} = 1$; the inverse formula returns $(1+0i)/(1-0) = 1$.

### Common mistake

Placing $\infty$ at the south pole. The projection is from the north pole, so $0$ goes to the south pole and $\infty$ to the north; swapping them reverses the orientation of every statement about vanishing and poles at infinity.
