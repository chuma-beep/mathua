# Hamiltonian Monte Carlo

Hamiltonian Monte Carlo augments the target with a momentum variable and simulates Hamiltonian dynamics. Gradients steer the proposal along level sets, so proposals are far less random than a random walk.

## Leapfrog steps

Each leapfrog step evaluates the gradient once. A trajectory of \(L\) steps therefore costs \(L\) gradient evaluations.

## The acceptance ratio

The Metropolis correction compares the initial and final Hamiltonian. Energy conservation makes that ratio close to one for a stable step size.

## Step size and trajectory length

A small step size reduces discretisation error but needs more steps. The no-U-turn criterion chooses the trajectory length adaptively.

To check your understanding, count the gradient calls, compare energies and balance step size.

Hamiltonian dynamics turns gradient information into distant, well-accepted proposals.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Hamiltonian Monte Carlo uses gradient information)

Augmenting the target with a momentum $p\sim\mathcal N(0,M)$ gives the Hamiltonian $H(q,p)=-\log\pi(q)+\frac12p^{\mathsf T}M^{-1}p$; leapfrog integration of Hamilton's equations followed by a Metropolis accept with probability $e^{-\Delta H}$ leaves $\pi$ invariant and explores far more efficiently than a random walk.

## Proof

Hamiltonian dynamics preserve $H$ exactly, so the acceptance probability would be one; the leapfrog integrator is symplectic and reversible, which bounds the energy error and makes the Metropolis correction exact. The volume-preserving property of the flow means no Jacobian appears in the acceptance ratio, and the gradient of the log-density directs proposals along level sets of the target.

## Worked example

**Step 1.** Target $N(0,1)$, mass 1, step $\epsilon=0.25$, 10 leapfrog steps.
**Step 2.** Starting at $q=0$, $p=1$: the trajectory traces a circle of radius 1 in $(q,p)$.
**Step 3.** After 10 steps the energy error is about $10^{-3}$, so the acceptance probability is $0.999$.

**Answer.** acceptance $0.999$ with a move of about one unit in $q$, against a random-walk proposal of the same size with acceptance near $0.5$.

**Check.** The energy error is $O(\epsilon^2)$ per step for leapfrog, so halving the step quarters it.

### Common mistake

using a step size so large that the energy error grows; the acceptance then collapses and the sampler behaves worse than a random walk.
