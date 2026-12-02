# Gauge transformations

A gauge transformation adds the gradient of a scalar function to a vector potential. The magnetic field, which is the curl of the potential, does not change.

## Adding a gradient

If A is a vector potential and g is a scalar function, the new potential is A plus grad g. Each component changes by the corresponding partial derivative of g. The field is the curl of the potential.

## The field is unchanged

The curl of a gradient is zero. Adding grad g therefore adds zero to the curl of A. The physical field described by the potential is unchanged.

## The gauge function

The scalar function g is called the gauge. Its value at a point is not physical by itself. Only differences of g and the resulting change in the potential matter.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.

## Theorem (gauge invariance of the curl)

If $A$ is a vector potential for $B$, that is $\nabla\times A = B$, then so is $A + \nabla\chi$ for any smooth scalar $\chi$. Consequently the magnetic field, and every physical quantity built from it, is unchanged by a gauge transformation. The condition $\nabla\cdot A = 0$ (Coulomb gauge) can always be achieved by choosing $\chi$ with $\Delta\chi = -\nabla\cdot A$.

## Proof

The curl of a gradient vanishes: for smooth $\chi$, $(\nabla\times\nabla\chi)_i = \epsilon_{ijk}\partial_j\partial_k\chi = 0$, because $\epsilon_{ijk}$ is antisymmetric in $(j,k)$ while the mixed partials are symmetric. Therefore $\nabla\times(A + \nabla\chi) = \nabla\times A = B$. For the Coulomb gauge, $\nabla\cdot(A + \nabla\chi) = \nabla\cdot A + \Delta\chi$, and the Poisson equation $\Delta\chi = -\nabla\cdot A$ has a solution on $\mathbb{R}^3$ once $\nabla\cdot A$ decays.

## Worked example

Let $B = (0,0,1)$ and $A_0 = \tfrac{1}{2}(-y, x, 0)$.

**Step 1.** Compute $\nabla\times A_0$: the third component is $\partial_x A_{0y} - \partial_y A_{0x} = \tfrac12 + \tfrac12 = 1$, the others zero. So $A_0$ is a potential for $B$.

**Step 2.** Apply the gauge transformation with $\chi = xyz$.

**Step 3.** Then $A_1 = A_0 + \nabla\chi = \left(-\tfrac{y}{2} + yz,\ \tfrac{x}{2} + xz,\ xy\right)$.

**Answer.** $\nabla\times A_1 = (0,0,1)$ as well.

**Check.** Directly: the third component is $\partial_x\left(\tfrac{x}{2} + xz\right) - \partial_y\left(-\tfrac{y}{2} + yz\right) = \left(\tfrac12 + z\right) - \left(-\tfrac12 + z\right) = 1$. The other components cancel pairwise by equality of mixed partials.

### Common mistake

Treating the vector potential as physical. Two different $A$ fields describe the same $B$; only gauge-invariant combinations such as $\oint A\cdot dl$ around a closed loop may be measured, and that equals the enclosed flux.
