# Stability of Equilibria

**Equilibrium:** $x^*$ with $f(x^*) = 0$ for $x' = f(x)$. **Stable** means nearby solutions stay nearby; **asymptotically stable** adds convergence to $x^*$; **unstable** means some nearby solution escapes.

## Worked: decay in x' = -2x

Solve $x' = -2x$ from $x(0) = x_0$:
1. Separate: $x(t) = x_0 e^{-2t}$.
2. Ratio after one unit of time: $x(1)/x(0) = e^{-2} \approx 0.135$.
3. Every start shrinks toward 0, so 0 is asymptotically stable.

So a negative rate constant is a contraction: the equilibrium pulls all nearby starts in.

## Worked: counting equilibria of x' = 4 - x^2

Find and classify equilibria for $x' = 4 - x^2$:
1. Set $4 - x^2 = 0$: equilibria at $x = 2$ and $x = -2$.
2. Between them $x' > 0$ (rightward flow); outside, $x' < 0$ (leftward flow).
3. So $x = 2$ attracts from the left and $x = -2$ repels to the right: both half-stable, neither asymptotically stable.

So counting (zero, one, or two equilibria as $\mu$ varies) comes before classifying.

## Linearization decides hyperbolic cases

For $x' = Ax$, the origin is asymptotically stable when every eigenvalue has negative real part, unstable when any has positive real part. Lyapunov's indirect method extends this: the Jacobian at an equilibrium classifies it whenever no eigenvalue sits on the imaginary axis. Centres (pure imaginary) stay stable but never asymptotic.

## Theorem (Lyapunov's direct method)

Consider $\dot X=F(X)$ with $F(0)=0$ and let $V$ be $C^1$ on a neighbourhood of 0 with $V(0)=0$ and $V(X)>0$ for $X\ne0$. If $\dot V=\nabla V\cdot F\le0$ there, the origin is stable; if $\dot V<0$ for $X\ne0$ it is asymptotically stable.

## Proof

Given $\varepsilon$ choose $\delta$ with $V(X)<\min_{|X|=\varepsilon}V$ whenever $|X|<\delta$, possible by continuity. Along any trajectory starting inside, $V$ is non-increasing, so $V(X(t))<V(X(0))<\min_{|X|=\varepsilon}V$, and the trajectory can never reach $|X|=\varepsilon$; that is stability. If $\dot V<0$ strictly, $V$ decreases to a limit along bounded orbits, and the only place where $\dot V=0$ is the origin, so the orbit converges there by LaSalle's invariance principle.

## Worked example

Take $x'=-x^3$ and $V=\tfrac12x^2$.

**Step 1.** $V>0$ off the origin and $V(0)=0$.

**Step 2.** $\dot V=x(-x^3)=-x^4<0$ for $x\ne0$.

**Answer.** The origin is asymptotically stable, though the linearisation $x'=0$ is neutral.

**Check.** The exact solution $x(t)=x_0/\sqrt{1+2x_0^2t}$ tends to 0 for every $x_0$, confirming the conclusion the linearisation could not reach.

### Common mistake

Concluding asymptotic stability from $\dot V\le0$ alone. That gives stability only; for $x'=0$ with $V=x^2$ we have $\dot V=0$ yet nothing converges.
