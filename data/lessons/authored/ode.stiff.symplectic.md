# Symplectic integrators

A symplectic integrator preserves the phase-space area of a Hamiltonian system. It does not conserve the energy exactly, but it conserves a nearby modified Hamiltonian and therefore keeps the energy bounded over long times.

## Symplectic map

A step is symplectic when its Jacobian satisfies the same identity as a Hamiltonian flow. The identity says that the map preserves the two-form that measures oriented area in phase space.

## Stormer-Verlet

For a separable Hamiltonian the method alternates a half kick from the potential with a full drift from the kinetic term and another half kick. It is explicit, second order and symplectic.

## Long-time behaviour

The energy error of a symplectic method oscillates within a bound instead of growing linearly. A nonsymplectic Runge-Kutta method of the same order drifts, which is why symplectic methods dominate long molecular and orbital integrations.

To check your understanding, write the preserving identity, split the Hamiltonian and compare energy errors.

Preserving the geometric structure matters more than a high order when the integration runs for millions of steps.

## Theorem (symplectic integrators have bounded energy error)

The Verlet method for $q''=-\nabla V(q)$,
$$p_{n+1/2}=p_n-\tfrac h2\nabla V(q_n),\quad q_{n+1}=q_n+hp_{n+1/2},\quad p_{n+1}=p_{n+1/2}-\tfrac h2\nabla V(q_{n+1}),$$
is symplectic, and for the harmonic oscillator it conserves the modified energy
$$H_h=\tfrac12\Bigl(p^2+q^2-\tfrac{h^2}{4}q^2\Bigr)$$
exactly, so the true energy oscillates in a band of width $O(h^2)$ rather than drifting.

## Proof

Each line of the method is a shear map in the $(q,p)$ plane, and shear maps have Jacobian determinant one, so the composition is symplectic and preserves area. For the harmonic oscillator $V=q^2/2$ the composition is linear, and a direct substitution shows that the quadratic form above is invariant; therefore $H$ itself, which differs from $H_h$ by $\tfrac{h^2}{8}q^2\le\tfrac{h^2}{4}H$, stays within $O(h^2)$ of its initial value for all time.

## Worked example

Take $q(0)=1$, $p(0)=0$, $h=0.1$, so $H=0.5$.

**Step 1.** $p_{1/2}=0-0.05(1)=-0.05$.

**Step 2.** $q_1=1+0.1(-0.05)=0.995$.

**Step 3.** $p_1=-0.05-0.05(0.995)=-0.09975$, so $H_1=\tfrac12(0.00995+0.99003)=0.49999$.

**Step 4.** Explicit Euler from the same data gives $q_1=1$, $p_1=-0.1$, $H_1=0.505$, and each later step multiplies the energy by $1+h^2=1.01$.

**Answer.** Verlet holds $H$ at $0.5$ to five digits; Euler has already gained $1\%$ and compounds it.

**Check.** After $n$ Euler steps $H_n=0.5(1.01)^n$; at $n=70$ that is $1.0$, twice the true energy, while Verlet's error stays below $0.0025$.

### Common mistake

Judging a symplectic method by its one-step local error. Its advantage is long-time structure preservation, and the trade is a modified energy that oscillates instead of the exact one.
