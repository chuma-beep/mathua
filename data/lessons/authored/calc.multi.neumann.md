# The Neumann problem

The Neumann problem prescribes the normal derivative on the boundary. A solution exists only when the boundary flux is compatible with the sources.

## Normal derivative

The normal derivative is the rate of change across the boundary. On an interval it reduces to the derivative at the endpoints. The sign depends on the chosen outward normal.

## Compatibility integral

The divergence theorem turns the boundary flux into the integral of the Laplacian. For a harmonic function the total flux must be zero. In one dimension the two endpoint derivatives must be opposites.

## Constant shift

If a function solves the Neumann problem, adding a constant gives another solution. The boundary derivative is unchanged. The solution is unique only up to that constant.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.

## Theorem (Neumann problem: compatibility and uniqueness up to a constant)

Let $\Omega$ be a bounded domain with smooth boundary. The problem $\Delta u = 0$ in $\Omega$, $\partial_\nu u = g$ on $\partial\Omega$ has a solution only if

$$\int_{\partial\Omega} g\,ds = 0,$$

and when a solution exists it is unique up to an additive constant.

## Proof

Integrate the identity $\Delta u = \nabla\cdot\nabla u$ over $\Omega$ and apply the divergence theorem:

$$0 = \int_\Omega \Delta u = \int_{\partial\Omega}\partial_\nu u\,ds = \int_{\partial\Omega} g\,ds,$$

which is the compatibility condition. For uniqueness, if $u_1$ and $u_2$ are solutions then $w = u_1 - u_2$ is harmonic with $\partial_\nu w = 0$. Green's first identity with $u = v = w$ gives $\int_\Omega |\nabla w|^2 = -\int_\Omega w\Delta w + \int_{\partial\Omega} w\partial_\nu w = 0$, so $\nabla w = 0$ and $w$ is constant. $\square$

## Worked example

Solve $\Delta u = 0$ in the unit disc with $\partial_\nu u = \cos\theta$ on the circle, where $\nu$ is the outward normal.

**Step 1.** Check compatibility: $\int_0^{2\pi}\cos\theta\,d\theta = 0$, so a solution may exist.

**Step 2.** Try the harmonic function $u = x = r\cos\theta$. Its normal derivative on the unit circle is $\nabla u\cdot\nu = (1,0)\cdot(x,y) = x = \cos\theta$, because $\nu = (x,y)$ there.

**Step 3.** Record the freedom: $u = x + C$ solves the problem for any constant $C$.

**Answer.** $u = x + C$; the value at the centre is determined only up to $C$.

**Check.** The mean of the normal derivative around the circle is zero, as the theorem requires, and $u = x + 7$ still has $\partial_\nu u = \cos\theta$.

### Common mistake

Data with nonzero mean, such as $\partial_\nu u = 1$, is not solvable: the integral of $g$ is $2\pi \neq 0$, and the divergence theorem forbids any solution. A computation that produces one has made a sign or normalisation error.
