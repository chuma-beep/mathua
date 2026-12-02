# Hamilton's equations

Hamilton's equations are the Euler-Lagrange equations rewritten in phase space. They are first order and symmetric, and the Hamiltonian is conserved whenever the Lagrangian has no explicit time dependence.

## From Lagrangian to Hamiltonian

The momentum is defined as the velocity derivative of the Lagrangian. The Hamiltonian is the Legendre transform in the velocities, and the Euler-Lagrange equation becomes two first-order equations.

## The equations

The position derivative is the momentum derivative of the Hamiltonian and the momentum derivative is minus the position derivative. The antisymmetric sign pattern is what distinguishes a Hamiltonian system from a gradient flow.

## Conservation

The total time derivative of the Hamiltonian equals its explicit time derivative. An autonomous Lagrangian therefore gives a conserved Hamiltonian, which is the energy for a mechanical system.

To check your understanding, define the momentum, write both equations and differentiate the Hamiltonian.

Hamilton's equations double the dimension of the state but halve the order, and the symmetry of the result is the reason the theory is geometrically natural.

## Theorem (Hamilton's equations)

Let $L(q,\dot q,t)$ be convex in $\dot q$ and define $p=\partial L/\partial\dot q$ and $H(q,p,t)=p\dot q-L$. Then the Euler–Lagrange equations are equivalent to
$$\dot q=\frac{\partial H}{\partial p},\qquad \dot p=-\frac{\partial H}{\partial q}.$$

## Proof

Differentiating $H=p\dot q-L$ gives $dH=\dot q\,dp+p\,d\dot q-L_qdq-L_{\dot q}d\dot q-L_tdt$. The $d\dot q$ terms cancel because $p=L_{\dot q}$, leaving $dH=\dot q\,dp-L_qdq-L_tdt$. Reading off the partials, $H_p=\dot q$ and $H_q=-L_q$. Since Euler–Lagrange says $\dot p=L_q$, the two equations follow; convexity makes $p\mapsto\dot q$ invertible, so the passage is reversible.

## Worked example

The harmonic oscillator: $L=\tfrac12m\dot q^2-\tfrac12kq^2$.

**Step 1.** $p=m\dot q$, so $H=\dfrac{p^2}{2m}+\dfrac{kq^2}{2}$.

**Step 2.** Hamilton's equations give $\dot q=p/m$ and $\dot p=-kq$.

**Step 3.** With $m=k=1$, $q(0)=1$, $p(0)=0$: $q=\cos t$, $p=-\sin t$.

**Answer.** $q=\cos t$; the energy $H=\tfrac12(p^2+q^2)=\tfrac12$ is constant.

**Check.** $\ddot q=\dot p=-q$, which is the original oscillator equation, and $\tfrac{d}{dt}H=p\dot p+q\dot q=-pq+qp=0$.

### Common mistake

Writing $\dot p=+\partial H/\partial q$, or forgetting the minus sign that comes from $H_q=-L_q$. The sign is what makes the flow area preserving.
