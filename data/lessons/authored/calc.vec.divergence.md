# Divergence

## The diagonal partials

The divergence of a field \((P, Q)\) is

\[\frac{\partial P}{\partial x} + \frac{\partial Q}{\partial y}.\]

It is the trace of the matrix of partials, where the scalar curl is its antisymmetric part, and the two share the same four derivatives.

In three dimensions the definition adds the third diagonal entry, so for \(\mathbf{F}=(P,Q,R)\),

\[\operatorname{div}\mathbf{F} = \frac{\partial P}{\partial x} + \frac{\partial Q}{\partial y} + \frac{\partial R}{\partial z} = \operatorname{tr} J_{\mathbf{F}}.\]

The trace reading explains why divergence is invariant under rotations of the coordinate axes: the trace of a matrix is, so a formula built from it does not depend on which directions were called \(x\) and \(y\). The curl's components are the off-diagonal differences, which are not invariant individually but form a vector that transforms correctly.

A computed example fixes the mechanics. For \(\mathbf{F}(x,y)=(x^{2},\,xy)\),

\[\operatorname{div}\mathbf{F} = \frac{\partial}{\partial x}x^{2} + \frac{\partial}{\partial y}xy = 2x + x = 3x,\]

so the field spreads at the right of the \(y\)-axis and contracts at the left, and along the axis itself the two effects cancel exactly.

The operator has a meaning that the formula only summarises. Take a small square around a point, let the field carry its edges for a moment, and measure how much area the square gains: the rate of gain per unit area is the divergence. That is why the divergence of a velocity field is the rate at which a fluid expands, and why it appears multiplied by the density in the continuity equation, the divergence is the differential form of a conservation law, with the flux integral of the next section as its integral form.

## Sources and sinks

A positive divergence says the field spreads out of a point, so the point acts like a source; a negative one says the field converges into it. For \(\mathbf{F} = (x, y)\) the divergence is \(1 + 1 = 2\) everywhere, which is the field radiating evenly from the origin.

A field can have zero curl and non-zero divergence, or the reverse, so the two operators carry independent information.

The radial field has a counterpart with the same divergence and a different shape. \(\mathbf{F}(x,y)=(2x,\,0)\) also has divergence 2, but it stretches only horizontally, and its picture looks nothing like the radial one. Divergence does not see the difference, because it measures the *net* expansion of a small patch rather than the motion along any particular direction: a patch stretched horizontally and compressed vertically has zero divergence despite moving in both, which is why a shear flow is incompressible.

Zero divergence has its own name: a field with \(\operatorname{div}\mathbf{F}=0\) is divergence-free, or solenoidal, and its flow is incompressible. The rotation field \(\mathbf{F}(x,y)=(-y,\,x)\) is the standard example. Its divergence is \(-1+1=0\) everywhere, so it neither sources nor sinks, while the field is plainly moving at every point except the origin, incompressible is not the same as stationary.

The identity that ties the two operators together is

\[\nabla\cdot(\nabla\times\mathbf{G}) = 0\]

for any twice-differentiable field \(\mathbf{G}\). The divergence of a curl vanishes because each term in it is a difference of two mixed second partials of the same component, and mixed partials commute. The converse statement, that a divergence-free field on a simply connected region is a curl, is the harder half, and it is the one that needs the region's topology.

## Divergence versus curl

Divergence measures the change in area of a small patch as it is carried by the field, and curl measures its rotation. A flow that is incompressible has zero divergence, and one that is irrotational has zero curl, which is why the pair appears together in every physical field theory.

The two are the symmetric and antisymmetric parts of the same derivative matrix, and that decomposition is why a general field is described by both. The matrix of partials of \(\mathbf{F}=(P,Q)\) is

\[J = \begin{pmatrix}P_{x}&P_{y}\\Q_{x}&Q_{y}\end{pmatrix},\]

whose trace \(P_{x}+Q_{y}\) is the divergence and whose off-diagonal antisymmetric part \(Q_{x}-P_{y}\) is the scalar curl. The remaining symmetric off-diagonal part, \(P_{y}+Q_{x}\), is a shear that neither operator reports, the reason two different fields can agree in both divergence and curl.

Helmholtz's theorem is the statement that this much data determines the field: on a suitable region a field is fixed by its divergence, its curl and its behaviour at the boundary. Electrostatics and magnetostatics are that theorem applied twice. \(\operatorname{div}\mathbf{E}=\rho/\varepsilon_{0}\) makes the charge the source of the electric field, \(\nabla\times\mathbf{E}=0\) says the electrostatic field is irrotational, and the magnetic field reverses the pattern: it is divergence-free, and its curl is the current.

The mixed example worth remembering is the field of a point charge, \(\mathbf{F}=\mathbf{r}/r^{3}\). It is curl-free everywhere and divergence-free everywhere except the origin, yet its flux through any closed surface around the origin is the same positive number. The divergence integrates to a nonzero total while vanishing at every point it is defined, which is the finite version of the delta function, and it is why the integral theorems are stated with the point removed.

## Theorem (divergence is the trace of the derivative)

For a $C^1$ field $F=(P,Q,R)$ the divergence $\nabla\cdot F=P_x+Q_y+R_z$ equals the trace of the Jacobian matrix $DF(p)$, and it is the limiting outward flux per unit volume:
$$\lim_{V\to\{p\}}\frac{1}{\operatorname{vol}(V)}\iint_{\partial V}F\cdot n\,dS=(\nabla\cdot F)(p).$$

## Proof

The Jacobian is $DF=\begin{pmatrix}P_x&P_y&P_z\\Q_x&Q_y&Q_z\\R_x&R_y&R_z\end{pmatrix}$, whose trace is $P_x+Q_y+R_z$. For a small cube of side $h$ centred at $p$, the flux through the pair of faces normal to the $x$-axis is $h^2\big(P(p+\tfrac h2 e_1)-P(p-\tfrac h2 e_1)\big)=h^3P_x(p)+o(h^3)$ by the mean value theorem, and the other two pairs give $h^3Q_y$ and $h^3R_z$. Dividing by the volume $h^3$ and letting $h\to0$ proves the limit.

## Worked example

Let $F(x,y,z)=(x^2,\;xy,\;z)$ and $p=(2,1,3)$.

**Step 1.** $P_x=2x$, so at $p$ it is $4$.

**Step 2.** $Q_y=x$, so at $p$ it is $2$.

**Step 3.** $R_z=1$.

**Step 4.** Sum: $4+2+1=7$.

**Answer.** $\nabla\cdot F(2,1,3)=7$, the flux density leaving a small ball there.

**Check.** A cube of side $0.1$ has volume $10^{-3}$, so the net flux should be near $0.007$. Each face pair contributes $(\text{face area})\times(\text{change across the side})$, that is $0.01\times0.1\times\partial_iF_i$: the $x$ pair gives $0.004$, the $y$ pair $0.002$ and the $z$ pair $0.001$, totalling $0.007$.

### Common mistake

Reading divergence as a vector. It is a scalar; the gradient is the vector.
