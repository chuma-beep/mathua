# Adiabatic invariants

An adiabatic invariant is a quantity that stays nearly constant when a parameter of a Hamiltonian system changes slowly. Action variables are the standard example, and their invariance explains the long-term order of slowly forced oscillators.

## Action variable

The action is the area enclosed by an orbit in phase space divided by two pi. For an oscillator it equals the energy divided by the frequency, so it measures amplitude squared times frequency.

## Slow parameter change

When a parameter changes on a time scale much longer than the period, the action changes by an amount of order the small parameter per period. The accumulated change stays bounded instead of growing.

## Consequence

If the frequency rises while the action is fixed, the energy rises in proportion. A swing pumped slowly gains amplitude, and the invariant predicts the gain without solving the full equation.

To check your understanding, write the action integral, compare the two time scales and hold the action fixed.

The invariant is approximate rather than exact, but its error stays bounded for exponentially long times in many systems.

## Theorem (adiabatic invariance of the action)

For a slowly varying oscillator $\ddot x+\omega^2(\varepsilon t)x=0$ with $\omega$ changing on the slow time $T=\varepsilon t$, the action $J=E/\omega$ is conserved up to $O(\varepsilon)$ over times $1/\varepsilon$, so the amplitude scales like $\omega^{-1/2}$.

## Proof

With $x=a\cos\theta$ and $\theta'=\omega$, the energy $E=\tfrac12(\dot x^2+\omega^2x^2)$ satisfies $E'=\varepsilon\omega_T\omega x^2$ to leading order. Averaging over a period, $\langle x^2\rangle=a^2/2=E/\omega^2$, so $\langle E'\rangle=\varepsilon\frac{\omega_T}{\omega}E$, which integrates to $E\propto\omega$. Hence $J=E/\omega$ is constant to this order, and $a^2\omega$ is constant.

## Worked example

A pendulum whose length shortens so that $\omega$ rises from $2$ to $1$; the amplitude starts at $1$.

**Step 1.** $J=E/\omega$ constant with $E=\tfrac12\omega^2a^2$, so $a^2\omega$ is constant.

**Step 2.** $a_2^2\cdot1=a_1^2\cdot2=2$, so $a_2=\sqrt2=1.4142$.

**Step 3.** At fixed $J=E/\omega$ the energy scales like $\omega$, so $E_1=\tfrac12(2^2)(1)=2$ and $E_2=\tfrac12(1^2)(2)=1$: the energy halves while the amplitude grows by $\sqrt2$.

**Answer.** Amplitude $1.4142$ when the frequency halves.

**Check.** $J_1=2/2=1$ and $J_2=1/1=1$: equal, as required.

### Common mistake

Assuming the energy is conserved. For a slow change of frequency the action is the adiabatic invariant, not the energy.
