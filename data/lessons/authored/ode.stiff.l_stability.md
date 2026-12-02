# L-stability

L-stability adds a vanishing stability function at infinity to A-stability. A very stiff mode is then annihilated in one step instead of being answered with a slowly decaying numerical ringing.

## The extra condition

The stability function must tend to zero as the real part of the step parameter tends to minus infinity. A-stability only requires the modulus to stay below one, which allows a limit of minus one.

## Backward Euler

Backward Euler has a stability function that decays to zero at infinity, so it is L-stable. The trapezoidal rule has a limit of minus one, so it is A-stable but not L-stable.

## Practical effect

An L-stable method damps a fast transient without oscillation. A merely A-stable method can produce a decaying alternation that a learner sees as numerical noise on a solution that should be smooth.

To check your understanding, state the limit at infinity, write its stability function and apply to a stiff mode.

L-stability is the condition that separates a usable stiff solver from one that rings on the fastest mode.

## Theorem (L-stability)

An A-stable method is L-stable if in addition $R(z)\to0$ as $z\to-\infty$ along the real axis. Implicit Euler and BDF methods are L-stable; the trapezoidal rule is not, because $R(z)\to-1$.

## Proof

On the test equation a single step multiplies the deviation by $R(h\lambda)$. For stiff modes $h\lambda\to-\infty$, so the numerical solution decays at the correct rate only if $R\to0$; if $R\to-1$ the fast mode survives as a persistent oscillation of constant amplitude. Implicit Euler gives $R=1/(1-z)\to0$, and the $k$-step BDF methods have rational $R$ with numerator degree below denominator, hence the same limit.

## Worked example

Solve $y'=-1000(y-\cos t)-\sin t$, whose exact solution is $\cos t$ plus a fast transient.

**Step 1.** Implicit Euler with $h=0.01$: $R=1/(1+10)=0.0909$ per step, so the transient dies within a few steps.

**Step 2.** The trapezoidal rule has $R=-0.818$, so the transient alternates in sign while decaying only as $0.818^n$.

**Step 3.** After ten steps that is $0.135$ of the initial amplitude: a visible sawtooth riding on the true solution.

**Answer.** Implicit Euler suppresses the stiff mode; the trapezoidal rule leaves a slow alternating error.

**Check.** $0.818^{50}=4.6\times10^{-5}$, so eventually both agree, but only after many more steps.

### Common mistake

Assuming every A-stable method handles stiffness equally. For output at moderate accuracy the non-L-stable method can need far smaller steps to hide the oscillation.
