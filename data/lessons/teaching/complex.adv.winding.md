# The Winding Number

## Winding around a point

The winding number of a closed curve around a point counts how many times the curve travels counterclockwise around that point. It is an integer, positive for counterclockwise motion, negative for clockwise motion and zero when the point lies outside the curve. The winding number is constant on each connected component of the complement of the curve.

For a curve parametrized by z of t, the winding number around a is the change in the argument of z of t minus a, divided by two pi. This definition is analytic rather than topological, but it agrees with the intuitive count. The curve must be closed and must not pass through the point.

Winding numbers are the reason contour integrals detect holes. The integral of one over z minus a around a closed curve equals two pi i times the winding number. Cauchy's theorem therefore holds for curves that wind zero times around every singularity, even if the curve is complicated.

## Computing the winding number

For a circle traversed once counterclockwise, the winding number around its centre is one. Around a point outside, it is zero. Reversing the orientation changes the sign. These two facts cover most textbook examples and provide a quick check before computing a full argument change.

For a curve that winds several times, the winding number is the net number of turns. A figure-eight curve can wind once around one lobe and once in the opposite direction around the other, giving zero for a point between the lobes. The winding number is additive when curves are concatenated, which makes it a homotopy invariant.

To compute it from a parametrization, track the argument continuously and count crossings of the negative real axis. Each counterclockwise crossing adds one, and each clockwise crossing subtracts one. The total is the winding number. This method works even when the curve is not a circle, as long as the point is not on the curve.

## Winding and argument change

The argument principle is the statement that the winding number of the image curve equals the zero count minus the pole count. This connects the topological winding number to the algebraic data of a meromorphic function. It is one of the clearest examples of topology influencing analysis.

The winding number also classifies maps from the circle to the punctured plane up to homotopy. Two such maps are homotopic exactly when they have the same winding number. This is the first nontrivial homotopy group computation and the prototype for degree theory in higher dimensions.

In applications, winding numbers detect whether a curve encloses a point and how many times. They are used in contour integration, in the stability criterion for feedback systems and in the definition of the index of a vector field. The integer is robust: small perturbations of the curve do not change it unless the curve crosses the point.

## Theorem (The winding number is an integer, constant on each component)

For a closed piecewise-smooth curve $\gamma$ and a point $a\notin\gamma$,
$$n(\gamma,a)=\frac{1}{2\pi i}\oint_\gamma\frac{dz}{z-a}$$
is an integer, is constant on each connected component of $\mathbb{C}\setminus\gamma$, and is zero on the unbounded component.

## Proof

Substitute $z=a+\gamma(t)-a$ and set $g(t)=\gamma(t)-a$, so
$$n=\frac{1}{2\pi i}\int_0^1\frac{g'(t)}{g(t)}\,dt .$$
Let $h(s)=\exp\!\big(\int_0^s g'(t)/g(t)\,dt\big)$. Then $\frac{d}{ds}\big(h(s)/g(s)\big)=0$, so $h(s)=g(s)/g(0)$ for all $s$; at $s=1$ this gives $e^{2\pi i n}=g(1)/g(0)=1$, hence $n\in\mathbb{Z}$. Continuity in $a$ for fixed $\gamma$ gives constancy on each component, since an integer-valued continuous function is locally constant. For $|a|$ larger than $\max|\gamma|$, the geometric series $\frac{1}{z-a}=-\frac1a\sum(z/a)^n$ converges uniformly on $\gamma$ and every term integrates to zero because $z^n$ has the primitive $z^{n+1}/(n+1)$ for $n\ge0$; hence $n=0$ there.

## Worked example

Compute the winding number of $\gamma(t)=2e^{it}+e^{2it}$, $0\le t\le2\pi$, about $a=1.5$ and about $a=4$.

**Step 1.** Factor the curve: $\gamma(t)=P(e^{it})$ with $P(z)=2z+z^2=z(z+2)$. So $\gamma$ is the image of the unit circle under $P$, and by the argument principle its winding number about $a$ equals the number of solutions of $P(z)=a$ inside $|z|<1$, counted with multiplicity.

**Step 2.** For $a=1.5$ solve $z^2+2z-1.5=0$, giving $z=-1\pm\sqrt{2.5}$, that is $z=0.58114$ or $z=-2.58114$. Only $0.58114$ lies inside the unit disc, and $P'(z)=2+2z\neq0$ there.

**Step 3.** For $a=4$ solve $z^2+2z-4=0$, giving $z=-1\pm\sqrt5$, that is $1.23607$ or $-3.23607$. Neither lies inside the unit disc.

**Step 4.** Hence the preimage counts are 1 and 0 respectively.

**Answer.** $n(\gamma,1.5)=1$ and $n(\gamma,4)=0$.

**Check.** Directly, $\gamma(t)=e^{it}(2+e^{it})$ and the second factor has $\operatorname{Re}(2+e^{it})=2+\cos t\ge1>0$, so it never winds about the origin and contributes no net change of argument; the first factor contributes exactly $2\pi$. That gives winding 1 about each point enclosed once, such as $1.5$, while 4 lies outside the curve, whose maximum modulus is 3 at $t=0$.

### Common mistake

Reading the winding number off a picture of crossings. A curve that crosses a ray twice may still wind once, and a tangency contributes nothing; only the integral over $dz/(z-a)$, equivalently the total change in argument divided by $2\pi$, is invariant.
