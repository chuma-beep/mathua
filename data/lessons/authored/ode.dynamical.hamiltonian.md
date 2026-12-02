# Hamiltonian systems

A Hamiltonian system conserves its Hamiltonian and preserves phase-space volume. Its trajectories lie on level sets of the Hamiltonian, so the phase portrait is a contour map.

## Hamilton's equations

The position derivative is the momentum derivative of the Hamiltonian and the momentum derivative is minus the position derivative. The mixed signs are what make the field divergence-free.

## Conservation

Differentiating the Hamiltonian along a trajectory and substituting the equations gives zero. The Hamiltonian is therefore constant on every orbit, and each orbit stays on one level set.

## Volume and spectra

The divergence of a Hamiltonian field is zero, so the flow preserves area in the plane and volume in higher dimensions. A linearised Hamiltonian system has eigenvalues in opposite pairs, which rules out a stable node.

To check your understanding, write both equations, differentiate the Hamiltonian and compute the divergence.

The level sets explain why a Hamiltonian system has no attractor, and the eigenvalue pairing explains why its fixed points are saddles or centres.

## Theorem (energy conservation and area preservation)

For $q'=\partial_pH$, $p'=-\partial_qH$ with $H\in C^2$, the Hamiltonian $H(q,p)$ is constant along solutions and the flow preserves area in the $(q,p)$ plane.

## Proof

$\frac{d}{dt}H=H_q q'+H_pp'=H_qH_p-H_pH_q=0$. For area, the divergence of the field $(\partial_pH,-\partial_qH)$ is $H_{pq}-H_{qp}=0$, so by Liouville's formula the Jacobian determinant of the flow is constant, equal to 1 at $t=0$.

## Worked example

The pendulum $H=\tfrac12p^2-\cos q$.

**Step 1.** $q'=p$, $p'=-\sin q$.

**Step 2.** $H$ is conserved, so orbits are level sets; the separatrix through $(\pi,0)$ has $H=1$.

**Answer.** Periodic libration inside the separatrix, rotation outside, equilibria at $q=0$ and $q=\pi$.

**Check.** At $(0,0)$, $H=-1$; at $(\pi,0)$, $H=1$; along the separatrix $p^2=2(1+\cos q)=4\cos^2(q/2)$.

### Common mistake

Reading conserved energy as stability. The pendulum's upright equilibrium $q=\pi$ has a saddle, hence instability, despite $H$ being conserved.
