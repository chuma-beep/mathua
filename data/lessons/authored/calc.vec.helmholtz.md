# Helmholtz decomposition

The Helmholtz decomposition writes a vector field as a curl-free part plus a divergence-free part. On a simply connected domain the decomposition is unique up to a harmonic term.

## Divergence-free part

The divergence measures the source density of a field. A field with zero divergence has no sources or sinks. The curl of a vector potential is always divergence-free.

## Curl-free part

The curl measures the local rotation of a field. A gradient field has zero curl. The gradient part of the decomposition carries the sources.

## Component count

In three dimensions a vector field has three components. The decomposition separates one scalar potential and one vector potential, with gauge freedom in the vector potential. A finite example can track each component separately.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Helmholtz decomposition)

Let $F$ be a smooth vector field on $\mathbb{R}^3$ decaying sufficiently fast at infinity. Then there are a scalar potential $\varphi$ and a vector potential $A$ with

$$F = -\nabla\varphi + \nabla\times A,$$

so that $F$ splits into an irrotational part (zero curl) and a solenoidal part (zero divergence).

## Proof

Take $\varphi$ to be the Newtonian potential of $-\nabla\cdot F$:

$$\varphi(x) = \frac{1}{4\pi}\int_{\mathbb{R}^3} \frac{\nabla\cdot F(y)}{|x-y|}\,dy,$$

which solves $\Delta\varphi = -\nabla\cdot F$ under the decay hypothesis. Then $G = F + \nabla\varphi$ satisfies $\nabla\cdot G = \nabla\cdot F + \Delta\varphi = 0$. By the vector-potential theorem on the simply connected $\mathbb{R}^3$, $G = \nabla\times A$. Substituting gives $F = -\nabla\varphi + \nabla\times A$. Decay at infinity makes the Poisson integral converge and removes the boundary terms in the integration by parts that produces $\Delta\varphi$.

## Worked example

Take $F = (x, y, 0)$.

**Step 1.** Divergence: $\nabla\cdot F = 1 + 1 + 0 = 2$, so $\Delta\varphi = -2$.

**Step 2.** The function $\varphi = -\tfrac{x^2+y^2}{2}$ has Laplacian $-2$, so it qualifies.

**Step 3.** Then $-\nabla\varphi = (x, y, 0) = F$, and the residual $G = F + \nabla\varphi$ is zero.

**Answer.** $F = -\nabla\left(-\tfrac{x^2+y^2}{2}\right) + \nabla\times 0$, purely irrotational.

**Check.** Take instead $F = (-y, x, 0)$, whose divergence is zero. Then $\varphi = 0$ and $A = \left(0, 0, -\tfrac{x^2+y^2}{2}\right)$ gives $\nabla\times A = (\partial_y A_z, -\partial_x A_z, 0) = (-y, x, 0) = F$, purely solenoidal. Both parts behave as the theorem predicts.

### Common mistake

Claiming the decomposition is unique. The gradient part is unique under the decay hypothesis, but $A$ is determined only up to a gradient: adding $\nabla\chi$ changes nothing. Uniqueness needs a gauge condition such as $\nabla\cdot A = 0$.
