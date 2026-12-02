# Coupled oscillators

Coupled oscillators turn into a linear system whose normal modes decouple the motion. Each mode oscillates at its own frequency, and the general solution is a sum of modes.

## The state

Each oscillator contributes a position and a velocity, so \(n\) masses give a first-order system of size \(2n\). The coupling appears as off-diagonal blocks in the system matrix.

## The stiffness matrix

The restoring forces form a symmetric stiffness matrix with \(n^{2}\) entries. Its eigenvectors are the mode shapes and its eigenvalues give the squared frequencies.

## Two equal masses

Two equal masses joined by a spring of stiffness \(k\) have squared normal frequencies 0 and \(2k\). The zero mode is the common translation and the other mode is the relative motion.

To check your understanding, count position and velocity, count the entries and find the zero mode.

Coupled motion is a linear system whose modes oscillate independently.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (normal modes of two coupled oscillators)

For equal masses $m$ and springs of stiffness $k$ between wall and mass, plus a coupling spring $k$, the equations $m x_1''=-kx_1+k(x_2-x_1)$, $m x_2''=-kx_2-k(x_2-x_1)$ decouple under $u=x_1+x_2$, $v=x_1-x_2$:
$$m u''=-ku,\qquad m v''=-(k+2k)v,$$
with angular frequencies $\sqrt{k/m}$ (symmetric mode) and $\sqrt{3k/m}$ (antisymmetric mode).

## Proof

Add the two equations: the coupling terms cancel, giving $m(x_1+x_2)''=-k(x_1+x_2)$. Subtract the second from the first: the $k(x_2-x_1)$ terms add, giving $m(x_1-x_2)''=-k(x_1-x_2)-2k(x_1-x_2)=-(k+2k)(x_1-x_2)$. Each decoupled equation is a harmonic oscillator, so the general solution is a sum of the two normal modes.

## Worked example

Take $m=1$, $k=1$, so frequencies $1$ and $\sqrt3$.

**Step 1.** Symmetric mode $x_1=x_2=A\cos t$: both masses move together, coupling spring unchanged, $x''=-x$.

**Step 2.** Antisymmetric mode $x_1=-x_2=A\cos\sqrt3t$: the coupling spring is stretched twice as much, restoring force $3x$.

**Step 3.** A generic motion like $x_1(0)=1$, $x_2(0)=0$ is a superposition, giving beats between the two frequencies.

**Answer.** $\omega_1=1$, $\omega_2=\sqrt3\approx1.732$.

**Check.** Substituting $x_1=\cos\sqrt3t$, $x_2=-\cos\sqrt3t$ into the first equation gives $-3\cos\sqrt3t=-1\cdot\cos\sqrt3t-\cos\sqrt3t\cdot2$, both sides equal.

### Common mistake

Keeping the coupling in both equations but ignoring it in the frequencies, which predicts a single resonance and misses the antisymmetric mode entirely.
